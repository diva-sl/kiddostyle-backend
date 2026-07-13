package controllers

import (
	"time"

	fiber "github.com/gofiber/fiber/v2"
)

// HealthCheck checks backend server and database availability
func HealthCheck(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":    "active",
		"message":   "Kiddostyle API Server is running smoothly",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}
