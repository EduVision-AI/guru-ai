package middleware

import (
	"guru-ai-gateway/internal/services"

	"github.com/gofiber/fiber/v2"
)

func Metrics(metrics *services.MetricsService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.Next()
	}
}
