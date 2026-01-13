package router

import (
	"com.zoronium/src/controllers"
	"github.com/gofiber/fiber/v2"
)

func HealthCheckRouter(app *fiber.App, controller *controllers.HealthCheckController) {
	// Health check routes
	app.Get("/health", controller.HealthCheck)
	app.Get("/health/readiness", controller.ReadinessCheck)
	app.Get("/health/liveness", controller.LivenessCheck)
}
