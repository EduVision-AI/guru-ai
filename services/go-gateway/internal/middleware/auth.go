package middleware

import (
	"context"
	"net/http"
	"strings"

	gwjwt "guru-ai-gateway/pkg/jwt"

	"github.com/gofiber/fiber/v2"

	"guru-ai-gateway/internal/services"
)

func Auth(jwtSvc *services.JWTService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if isPublicPath(c.Path()) {
			return c.Next()
		}
		token := extractTokenFromFiber(c)
		if token == "" {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "missing bearer token"})
		}
		claims, err := jwtSvc.ValidateToken(context.Background(), token)
		if err != nil {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
		}
		c.Locals("claims", claims)
		c.Locals("user_id", claims.UserID)
		c.Locals("user_role", claims.Role)
		c.Locals("session_id", claims.SessionID)
		c.Locals("device_id", claims.DeviceID)
		return c.Next()
	}
}

func isPublicPath(path string) bool {
	public := []string{"/health", "/metrics", "/", "/api/v1/auth/login", "/api/v1/auth/register"}
	for _, item := range public {
		if path == item {
			return true
		}
	}
	return false
}

func extractTokenFromFiber(c *fiber.Ctx) string {
	queryToken := c.Query("token")
	if strings.TrimSpace(queryToken) != "" {
		return strings.TrimSpace(queryToken)
	}
	authHeader := c.Get("Authorization")
	if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		return strings.TrimSpace(authHeader[7:])
	}
	return ""
}

func claimsFromLocals(value any) *gwjwt.Claims {
	if claims, ok := value.(*gwjwt.Claims); ok {
		return claims
	}
	return nil
}
