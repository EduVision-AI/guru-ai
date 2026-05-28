package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"guru-ai-gateway/internal/services"
)

func Logger(log *zap.Logger, metrics *services.MetricsService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		status := c.Response().StatusCode()
		elapsed := time.Since(start)
		route := c.Route().Path
		requestID, _ := c.Locals("request_id").(string)
		userID, _ := c.Locals("user_id").(string)
		roomID, _ := c.Locals("room_id").(string)
		connectionID, _ := c.Locals("connection_id").(string)
		websocketSession, _ := c.Locals("session_id").(string)
		fields := []zap.Field{
			zap.String("request_id", requestID),
			zap.String("user_id", userID),
			zap.String("route", route),
			zap.Int64("latency_ms", elapsed.Milliseconds()),
			zap.String("websocket_session", websocketSession),
			zap.String("room_id", roomID),
			zap.String("connection_id", connectionID),
			zap.Int("status_code", status),
		}
		if err != nil {
			fields = append(fields, zap.String("error_message", err.Error()))
			log.Error("request completed", fields...)
		} else {
			log.Info("request completed", fields...)
		}
		metrics.ObserveRequest(route, c.Method(), status, elapsed)
		return err
	}
}
