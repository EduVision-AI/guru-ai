package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"guru-ai-gateway/internal/config"
	"guru-ai-gateway/internal/services"
	gwjwt "guru-ai-gateway/pkg/jwt"
	"guru-ai-gateway/pkg/utils"
)

func RateLimit(cfg *config.Config, redisSvc *services.RedisService, metrics *services.MetricsService, log *zap.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		category, limit := rateLimitCategory(cfg, c.Path())
		if limit <= 0 {
			return c.Next()
		}
		identity := requestIdentity(c)
		key := fmt.Sprintf("ratelimit:%s:%s", category, identity)
		allowed, _, err := redisSvc.AllowSlidingWindow(context.Background(), key, limit, cfg.RateLimitWindow, utils.NewID())
		if err != nil {
			log.Warn("rate limit check failed, allowing request", zap.Error(err), zap.String("key", key))
			return c.Next()
		}
		if !allowed {
			metrics.BlockRateLimit(category)
			return c.Status(http.StatusTooManyRequests).JSON(fiber.Map{"error": "rate limit exceeded", "category": category})
		}
		return c.Next()
	}
}

func rateLimitCategory(cfg *config.Config, path string) (string, int) {
	switch {
	case strings.Contains(path, "/api/v1/auth/login"):
		return "login", cfg.LoginLimit
	case strings.Contains(path, "/api/v1/chat") || strings.Contains(path, "/ws/chat"):
		return "chat", cfg.ChatLimit
	case strings.Contains(path, "/api/v1/upload"):
		return "upload", cfg.UploadLimit
	default:
		return "anonymous", cfg.AnonymousLimit
	}
}

func requestIdentity(c *fiber.Ctx) string {
	if claims, ok := c.Locals("claims").(*gwjwt.Claims); ok && claims != nil && claims.UserID != "" {
		return fmt.Sprintf("user:%s:ip:%s", claims.UserID, c.IP())
	}
	if userID, ok := c.Locals("user_id").(string); ok && userID != "" {
		return fmt.Sprintf("user:%s:ip:%s", userID, c.IP())
	}
	return fmt.Sprintf("ip:%s", c.IP())
}
