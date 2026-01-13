package router

import (
	"com.zoronium/pkg/crypto"
	"com.zoronium/src/controllers"
	"com.zoronium/src/middleware"
	"github.com/gofiber/fiber/v2"
)

// SetupAuthRoutes configures all auth-related routes
func SetupAuthRoutes(
	app *fiber.App,
	authController *controllers.AuthController,
	jwtManager *crypto.JWTManager,
	loginLimiter *middleware.RateLimiter,
	refreshLimiter *middleware.RateLimiter,
	introspectLimiter *middleware.RateLimiter,
) {
	// Public API v1
	v1 := app.Group("/v1/auth")

	// Public endpoints (no auth required)
	v1.Post("/register", authController.Register)
	v1.Post("/login", loginLimiter.Middleware(), authController.Login)
	v1.Post("/refresh", refreshLimiter.Middleware(), authController.Refresh)
	v1.Post("/logout", authController.Logout)
	v1.Get("/introspect", introspectLimiter.Middleware(), authController.Introspect)

	// Protected endpoints (require JWT)
	v1.Get("/me", middleware.JWTMiddleware(jwtManager), authController.Me)

	// Internal API (for service-to-service communication)
	internal := app.Group("/internal")
	internal.Get("/users/:id", authController.GetUserByID)

	// JWKS endpoint for public key exposure
	app.Get("/jwks.json", func(c *fiber.Ctx) error {
		return c.JSON(jwtManager.GetJWKS())
	})
}
