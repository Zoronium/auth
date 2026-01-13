package main

import (
	"os"
	"time"

	"com.zoronium/pkg/crypto"
	"com.zoronium/src/config"
	"com.zoronium/src/controllers"
	"com.zoronium/src/metrics"
	"com.zoronium/src/middleware"

	"io/ioutil"
	"path/filepath"
	"sort"
	"strings"

	"com.zoronium/src/repository"
	"com.zoronium/src/router"
	"com.zoronium/src/services"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

func main() {
	err := godotenv.Load()

	// Configure structured logging with zerolog
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})

	log.Info().Msg("Starting Auth Service...")

	// Load configuration
	cfg := config.LoadConfig()

	// Connect to database
	db, err := config.ConnectDatabase(&cfg.Database)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}

	// Run SQL migrations from migrations/ to avoid GORM introspection issues
	log.Info().Msg("Running database migrations from migrations/...")
	if err := applySQLMigrations(db, "migrations"); err != nil {
		log.Fatal().Err(err).Msg("Failed to apply SQL migrations")
	}
	log.Info().Msg("Database migrations completed")

	// Initialize crypto components
	jwtManager, err := crypto.NewJWTManager()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize JWT manager")
	}
	log.Info().Str("key_id", jwtManager.GetKeyID()).Msg("JWT manager initialized")

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	tokenRepo := repository.NewRefreshTokenRepository(db)
	roleRepo := repository.NewRoleRepository(db)

	// Initialize services
	authService := services.NewAuthService(
		userRepo,
		tokenRepo,
		roleRepo,
		jwtManager,
		log.Logger,
	)

	// Initialize controllers
	authController := controllers.NewAuthController(authService, log.Logger)

	// Initialize rate limiters
	loginLimiter := middleware.NewRateLimiter(cfg.Security.RateLimitLogin, cfg.Security.RateLimitWindow)
	refreshLimiter := middleware.NewRateLimiter(cfg.Security.RateLimitRefresh, cfg.Security.RateLimitWindow)
	introspectLimiter := middleware.NewRateLimiter(cfg.Security.RateLimitIntrospect, cfg.Security.RateLimitWindow)

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "Auth Service v1.0.0",
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
		ErrorHandler: customErrorHandler,
	})

	// Global middleware
	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(logger.New(logger.Config{
		Format:     "${time} | ${status} | ${latency} | ${method} ${path}\n",
		TimeFormat: "2006-01-02 15:04:05",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	// Health check endpoint
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":    "healthy",
			"service":   "auth-service",
			"timestamp": time.Now().Unix(),
		})
	})

	// Metrics endpoint
	app.Get("/metrics", metrics.PrometheusHandler())

	// Setup auth routes
	router.SetupAuthRoutes(
		app,
		authController,
		jwtManager,
		loginLimiter,
		refreshLimiter,
		introspectLimiter,
	)

	// Root endpoint
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Auth Service API",
			"version": "1.0.0",
			"endpoints": fiber.Map{
				"health":   "/health",
				"metrics":  "/metrics",
				"jwks":     "/jwks.json",
				"v1_auth":  "/v1/auth/*",
				"internal": "/internal/*",
			},
		})
	})

	// Start server
	port := cfg.Server.Port
	log.Info().
		Str("port", port).
		Str("env", os.Getenv("ENV")).
		Msg("Auth Service is running")

	if err := app.Listen(":" + port); err != nil {
		log.Fatal().Err(err).Msg("Failed to start server")
	}
}

// customErrorHandler handles errors globally
func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	log.Error().
		Err(err).
		Int("status", code).
		Str("path", c.Path()).
		Str("method", c.Method()).
		Msg("Request error")

	return c.Status(code).JSON(fiber.Map{
		"error": message,
		"code":  code,
	})
}

// applySQLMigrations reads .up.sql files from the given directory and executes them in alphabetical order.
func applySQLMigrations(db *gorm.DB, dir string) error {
	files, err := ioutil.ReadDir(dir)
	if err != nil {
		return err
	}

	var sqlFiles []string
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		name := f.Name()
		if filepath.Ext(name) == ".sql" && (filepath.Ext(name) == ".sql") {
			// consider only .up.sql files
			if len(name) > 7 && name[len(name)-7:] == ".up.sql" {
				sqlFiles = append(sqlFiles, filepath.Join(dir, name))
			}
		}
	}

	sort.Strings(sqlFiles)

	for _, path := range sqlFiles {
		b, err := ioutil.ReadFile(path)
		if err != nil {
			return err
		}
		sql := string(b)
		if err := db.Exec(sql).Error; err != nil {
			// tolerate duplicate-relation / already-exists errors (e.g. indexes, constraints)
			if strings.Contains(err.Error(), "already exists") || strings.Contains(err.Error(), "42P07") {
				log.Warn().Err(err).Str("migration", path).Msg("Skipping migration error (already exists)")
				continue
			}
			return err
		}
		log.Info().Str("migration", path).Msg("Applied migration")
	}

	return nil
}
