package middleware

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"guru-ai-gateway/internal/config"
)

type contextKey string

const requestIDKey contextKey = "request_id"

func RequestID(cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		requestID := c.Get(cfg.RequestIDHeader)
		if requestID == "" {
			requestID = uuid.NewString()
		}
		c.Set(cfg.RequestIDHeader, requestID)
		c.Locals("request_id", requestID)
		c.SetUserContext(context.WithValue(context.Background(), requestIDKey, requestID))
		return c.Next()
	}
}

func RequestIDFromContext(ctx context.Context) string {
	value, _ := ctx.Value(requestIDKey).(string)
	return value
}
