package controllers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

type HealthCheckController struct {
	Log *logrus.Logger
}

func NewHealthCheckController(log *logrus.Logger) *HealthCheckController {
	return &HealthCheckController{
		Log: log,
	}
}

func (h *HealthCheckController) HealthCheck(c *fiber.Ctx) error {
	h.Log.Info("Health check endpoint called")

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "ok",
		"service": "auth-service",
		"message": "Service is healthy",
	})
}

func (h *HealthCheckController) ReadinessCheck(c *fiber.Ctx) error {
	h.Log.Info("Readiness check endpoint called")

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "ready",
		"message": "Service is ready to accept requests",
	})
}

func (h *HealthCheckController) LivenessCheck(c *fiber.Ctx) error {
	h.Log.Info("Liveness check endpoint called")

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "alive",
		"message": "Service is alive",
	})
}
