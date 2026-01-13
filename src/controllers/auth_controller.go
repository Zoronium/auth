package controllers

import (
	"errors"

	"com.zoronium/src/middleware"
	"com.zoronium/src/model"
	"com.zoronium/src/repository"
	"com.zoronium/src/services"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

// AuthController handles HTTP requests for authentication
type AuthController struct {
	authService *services.AuthService
	log         zerolog.Logger
}

// NewAuthController creates a new auth controller
func NewAuthController(authService *services.AuthService, log zerolog.Logger) *AuthController {
	return &AuthController{
		authService: authService,
		log:         log,
	}
}

// Register handles user registration
// POST /v1/auth/register
func (ac *AuthController) Register(c *fiber.Ctx) error {
	var req model.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	// Basic validation
	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "email and password are required",
		})
	}

	if len(req.Password) < 8 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "password must be at least 8 characters",
		})
	}

	user, err := ac.authService.Register(&req)
	if err != nil {
		if errors.Is(err, repository.ErrUserAlreadyExists) {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error": "user already exists",
			})
		}
		ac.log.Error().Err(err).Msg("Registration failed")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "registration failed",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "user registered successfully",
		"user":    user,
	})
}

// Login handles user authentication
// POST /v1/auth/login
func (ac *AuthController) Login(c *fiber.Ctx) error {
	var req model.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "email and password are required",
		})
	}

	tokens, err := ac.authService.Login(&req)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "invalid credentials",
			})
		}
		if errors.Is(err, services.ErrUserLocked) {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "account is locked",
			})
		}
		ac.log.Error().Err(err).Msg("Login failed")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "login failed",
		})
	}

	return c.Status(fiber.StatusOK).JSON(tokens)
}

// Refresh handles token refresh
// POST /v1/auth/refresh
func (ac *AuthController) Refresh(c *fiber.Ctx) error {
	var req model.RefreshTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if req.RefreshToken == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "refresh token is required",
		})
	}

	tokens, err := ac.authService.RefreshToken(req.RefreshToken)
	if err != nil {
		if errors.Is(err, services.ErrInvalidToken) ||
			errors.Is(err, services.ErrTokenExpired) ||
			errors.Is(err, services.ErrTokenRevoked) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "invalid or expired refresh token",
			})
		}
		if errors.Is(err, services.ErrUserLocked) {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "account is locked",
			})
		}
		ac.log.Error().Err(err).Msg("Token refresh failed")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "token refresh failed",
		})
	}

	return c.Status(fiber.StatusOK).JSON(tokens)
}

// Logout handles user logout
// POST /v1/auth/logout
func (ac *AuthController) Logout(c *fiber.Ctx) error {
	var req model.RefreshTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if req.RefreshToken == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "refresh token is required",
		})
	}

	if err := ac.authService.Logout(req.RefreshToken); err != nil {
		ac.log.Error().Err(err).Msg("Logout failed")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "logout failed",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "logged out successfully",
	})
}

// Introspect validates and returns token information
// GET /v1/auth/introspect
func (ac *AuthController) Introspect(c *fiber.Ctx) error {
	// Get token from Authorization header
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "missing authorization header",
		})
	}

	// Extract Bearer token
	var tokenString string
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		tokenString = authHeader[7:]
	} else {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid authorization header format",
		})
	}

	response, err := ac.authService.IntrospectToken(tokenString)
	if err != nil {
		ac.log.Error().Err(err).Msg("Token introspection failed")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "introspection failed",
		})
	}

	return c.Status(fiber.StatusOK).JSON(response)
}

// GetUserByID retrieves user information (internal endpoint)
// GET /internal/users/:id
func (ac *AuthController) GetUserByID(c *fiber.Ctx) error {
	idParam := c.Params("id")
	userID, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user ID",
		})
	}

	user, err := ac.authService.GetUserByID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "user not found",
			})
		}
		ac.log.Error().Err(err).Msg("Failed to get user")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get user",
		})
	}

	return c.Status(fiber.StatusOK).JSON(user)
}

// Me returns the current authenticated user information
// GET /v1/auth/me (protected endpoint)
func (ac *AuthController) Me(c *fiber.Ctx) error {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}

	user, err := ac.authService.GetUserByID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "user not found",
			})
		}
		ac.log.Error().Err(err).Msg("Failed to get user")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get user",
		})
	}

	return c.Status(fiber.StatusOK).JSON(user)
}
