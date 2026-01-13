package services

import (
	"errors"
	"fmt"
	"time"

	"com.zoronium/pkg/crypto"
	"com.zoronium/src/model"
	"com.zoronium/src/repository"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid token")
	ErrTokenExpired       = errors.New("token expired")
	ErrTokenRevoked       = errors.New("token revoked")
	ErrUserLocked         = errors.New("user account is locked")
)

// AuthService handles authentication business logic
type AuthService struct {
	userRepo   *repository.UserRepository
	tokenRepo  *repository.RefreshTokenRepository
	roleRepo   *repository.RoleRepository
	jwtManager *crypto.JWTManager
	log        zerolog.Logger
}

// NewAuthService creates a new auth service
func NewAuthService(
	userRepo *repository.UserRepository,
	tokenRepo *repository.RefreshTokenRepository,
	roleRepo *repository.RoleRepository,
	jwtManager *crypto.JWTManager,
	log zerolog.Logger,
) *AuthService {
	return &AuthService{
		userRepo:   userRepo,
		tokenRepo:  tokenRepo,
		roleRepo:   roleRepo,
		jwtManager: jwtManager,
		log:        log,
	}
}

// Register creates a new user account
func (s *AuthService) Register(req *model.RegisterRequest) (*model.UserResponse, error) {
	s.log.Info().Str("email", req.Email).Msg("Registering new user")

	// Hash password
	passwordHash, err := crypto.HashPassword(req.Password)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to hash password")
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	user := &model.User{
		Email:        req.Email,
		PasswordHash: passwordHash,
		Status:       model.UserStatusActive,
	}

	if err := s.userRepo.CreateUser(user); err != nil {
		if errors.Is(err, repository.ErrUserAlreadyExists) {
			return nil, err
		}
		s.log.Error().Err(err).Msg("Failed to create user")
		return nil, err
	}

	s.log.Info().Str("user_id", user.ID.String()).Msg("User registered successfully")
	return model.NewUserResponse(user), nil
}

// Login authenticates a user and returns tokens
func (s *AuthService) Login(req *model.LoginRequest) (*model.TokenPair, error) {
	s.log.Info().Str("email", req.Email).Msg("User login attempt")

	// Get user by email
	user, err := s.userRepo.GetUserByEmail(req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			s.log.Warn().Str("email", req.Email).Msg("Login failed: user not found")
			return nil, ErrInvalidCredentials
		}
		s.log.Error().Err(err).Msg("Failed to get user")
		return nil, err
	}

	// Check if user is locked
	if user.Status == model.UserStatusLocked {
		s.log.Warn().Str("user_id", user.ID.String()).Msg("Login failed: user locked")
		return nil, ErrUserLocked
	}

	// Verify password
	valid, err := crypto.VerifyPassword(req.Password, user.PasswordHash)
	if err != nil || !valid {
		s.log.Warn().Str("user_id", user.ID.String()).Msg("Login failed: invalid password")
		return nil, ErrInvalidCredentials
	}

	// Get user roles
	roles, err := s.userRepo.GetUserRoles(user.ID)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to get user roles")
		roles = []string{} // Continue with empty roles
	}

	// Generate access token
	accessToken, err := s.jwtManager.GenerateAccessToken(user, roles)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to generate access token")
		return nil, err
	}

	// Generate refresh token
	refreshTokenString, err := crypto.GenerateSecureToken(32)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to generate refresh token")
		return nil, err
	}

	// Hash and store refresh token
	refreshTokenHash := crypto.HashToken(refreshTokenString)
	refreshToken := &model.RefreshToken{
		UserID:    user.ID,
		Hash:      refreshTokenHash,
		ExpiresAt: time.Now().Add(crypto.RefreshTokenDuration),
		Revoked:   false,
	}

	if err := s.tokenRepo.CreateRefreshToken(refreshToken); err != nil {
		s.log.Error().Err(err).Msg("Failed to store refresh token")
		return nil, err
	}

	s.log.Info().Str("user_id", user.ID.String()).Msg("User logged in successfully")

	return &model.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshTokenString,
		ExpiresIn:    int(crypto.AccessTokenDuration.Seconds()),
		TokenType:    "Bearer",
		IssuedAt:     time.Now(),
	}, nil
}

// RefreshToken validates refresh token and issues new tokens
func (s *AuthService) RefreshToken(refreshTokenString string) (*model.TokenPair, error) {
	s.log.Info().Msg("Refresh token request")

	// Hash the provided token
	tokenHash := crypto.HashToken(refreshTokenString)

	// Get token from database
	refreshToken, err := s.tokenRepo.GetRefreshTokenByHash(tokenHash)
	if err != nil {
		if errors.Is(err, repository.ErrTokenNotFound) {
			s.log.Warn().Msg("Refresh failed: token not found")
			return nil, ErrInvalidToken
		}
		s.log.Error().Err(err).Msg("Failed to get refresh token")
		return nil, err
	}

	// Check if token is revoked
	if refreshToken.Revoked {
		s.log.Warn().Str("token_id", refreshToken.ID.String()).Msg("Refresh failed: token revoked")
		return nil, ErrTokenRevoked
	}

	// Check if token is expired
	if time.Now().After(refreshToken.ExpiresAt) {
		s.log.Warn().Str("token_id", refreshToken.ID.String()).Msg("Refresh failed: token expired")
		return nil, ErrTokenExpired
	}

	// Get user
	user, err := s.userRepo.GetUserByID(refreshToken.UserID)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to get user")
		return nil, err
	}

	// Check if user is locked
	if user.Status == model.UserStatusLocked {
		s.log.Warn().Str("user_id", user.ID.String()).Msg("Refresh failed: user locked")
		return nil, ErrUserLocked
	}

	// Revoke old refresh token (token rotation)
	if err := s.tokenRepo.RevokeRefreshToken(refreshToken.ID); err != nil {
		s.log.Error().Err(err).Msg("Failed to revoke old refresh token")
		return nil, err
	}

	// Get user roles
	roles, err := s.userRepo.GetUserRoles(user.ID)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to get user roles")
		roles = []string{}
	}

	// Generate new access token
	accessToken, err := s.jwtManager.GenerateAccessToken(user, roles)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to generate access token")
		return nil, err
	}

	// Generate new refresh token
	newRefreshTokenString, err := crypto.GenerateSecureToken(32)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to generate refresh token")
		return nil, err
	}

	// Hash and store new refresh token
	newRefreshTokenHash := crypto.HashToken(newRefreshTokenString)
	newRefreshToken := &model.RefreshToken{
		UserID:    user.ID,
		Hash:      newRefreshTokenHash,
		ExpiresAt: time.Now().Add(crypto.RefreshTokenDuration),
		Revoked:   false,
	}

	if err := s.tokenRepo.CreateRefreshToken(newRefreshToken); err != nil {
		s.log.Error().Err(err).Msg("Failed to store new refresh token")
		return nil, err
	}

	s.log.Info().Str("user_id", user.ID.String()).Msg("Token refreshed successfully")

	return &model.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: newRefreshTokenString,
		ExpiresIn:    int(crypto.AccessTokenDuration.Seconds()),
		TokenType:    "Bearer",
		IssuedAt:     time.Now(),
	}, nil
}

// Logout revokes a refresh token
func (s *AuthService) Logout(refreshTokenString string) error {
	s.log.Info().Msg("Logout request")

	// Hash the provided token
	tokenHash := crypto.HashToken(refreshTokenString)

	// Get token from database
	refreshToken, err := s.tokenRepo.GetRefreshTokenByHash(tokenHash)
	if err != nil {
		if errors.Is(err, repository.ErrTokenNotFound) {
			// Token doesn't exist, consider logout successful
			return nil
		}
		s.log.Error().Err(err).Msg("Failed to get refresh token")
		return err
	}

	// Revoke token
	if err := s.tokenRepo.RevokeRefreshToken(refreshToken.ID); err != nil {
		s.log.Error().Err(err).Msg("Failed to revoke refresh token")
		return err
	}

	s.log.Info().Str("user_id", refreshToken.UserID.String()).Msg("User logged out successfully")
	return nil
}

// IntrospectToken validates and returns information about an access token
func (s *AuthService) IntrospectToken(tokenString string) (*model.IntrospectResponse, error) {
	// Validate token
	claims, err := s.jwtManager.ValidateAccessToken(tokenString)
	if err != nil {
		s.log.Warn().Err(err).Msg("Token introspection failed")
		return &model.IntrospectResponse{Active: false}, nil
	}

	// Check if user still exists and is active
	user, err := s.userRepo.GetUserByID(claims.UserID)
	if err != nil || user.Status != model.UserStatusActive {
		return &model.IntrospectResponse{Active: false}, nil
	}

	return &model.IntrospectResponse{
		Active:    true,
		UserID:    claims.UserID,
		Email:     claims.Email,
		ExpiresAt: claims.ExpiresAt.Unix(),
		IssuedAt:  claims.IssuedAt.Unix(),
	}, nil
}

// GetUserByID retrieves user information by ID (internal use)
func (s *AuthService) GetUserByID(id uuid.UUID) (*model.UserResponse, error) {
	user, err := s.userRepo.GetUserByID(id)
	if err != nil {
		return nil, err
	}
	return model.NewUserResponse(user), nil
}
