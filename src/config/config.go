package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Security SecurityConfig
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	AccessTokenDuration  time.Duration
	RefreshTokenDuration time.Duration
	Issuer               string
	Audience             string
}

// SecurityConfig holds security settings
type SecurityConfig struct {
	RateLimitLogin      int
	RateLimitRefresh    int
	RateLimitIntrospect int
	RateLimitWindow     time.Duration
}

// LoadConfig loads configuration from environment variables
func LoadConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port:         getEnv("PORT", "3000"),
			ReadTimeout:  getDurationEnv("SERVER_READ_TIMEOUT", 10*time.Second),
			WriteTimeout: getDurationEnv("SERVER_WRITE_TIMEOUT", 10*time.Second),
			IdleTimeout:  getDurationEnv("SERVER_IDLE_TIMEOUT", 120*time.Second),
		},
		Database: *NewDatabaseConfig(),
		JWT: JWTConfig{
			AccessTokenDuration:  getDurationEnv("JWT_ACCESS_DURATION", 15*time.Minute),
			RefreshTokenDuration: getDurationEnv("JWT_REFRESH_DURATION", 7*24*time.Hour),
			Issuer:               getEnv("JWT_ISSUER", "auth-service"),
			Audience:             getEnv("JWT_AUDIENCE", "api"),
		},
		Security: SecurityConfig{
			RateLimitLogin:      getIntEnv("RATE_LIMIT_LOGIN", 5),
			RateLimitRefresh:    getIntEnv("RATE_LIMIT_REFRESH", 10),
			RateLimitIntrospect: getIntEnv("RATE_LIMIT_INTROSPECT", 20),
			RateLimitWindow:     getDurationEnv("RATE_LIMIT_WINDOW", 1*time.Minute),
		},
	}
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
