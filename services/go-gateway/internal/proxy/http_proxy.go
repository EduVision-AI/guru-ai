package proxy

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"guru-ai-gateway/internal/config"
	"guru-ai-gateway/internal/services"
)

type HTTPProxy struct {
	cfg    *config.Config
	redis  *services.RedisService
	log    *zap.Logger
	client *http.Client
}

func NewHTTPProxy(cfg *config.Config, redisSvc *services.RedisService, log *zap.Logger) *HTTPProxy {
	return &HTTPProxy{
		cfg:    cfg,
		redis:  redisSvc,
		log:    log,
		client: &http.Client{Timeout: cfg.ProxyTimeout},
	}
}

func (p *HTTPProxy) Handler(c *fiber.Ctx) error {
	target, ok := p.targetURL(c.Path())
	if !ok {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "route not proxied"})
	}
	ctx, cancel := context.WithTimeout(context.Background(), p.cfg.ProxyTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, c.Method(), target.String(), bytes.NewReader(c.Body()))
	if err != nil {
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{"error": err.Error()})
	}
	p.copyRequestHeaders(req.Header, c)
	req.Header.Set("X-Request-ID", firstNonEmpty(c.Get("X-Request-ID"), localString(c.Locals("request_id"))))
	if userID, ok := c.Locals("user_id").(string); ok && userID != "" {
		req.Header.Set("X-User-ID", userID)
	}
	if role, ok := c.Locals("user_role").(string); ok && role != "" {
		req.Header.Set("X-User-Role", role)
	}
	if sessionID, ok := c.Locals("session_id").(string); ok && sessionID != "" {
		req.Header.Set("X-Session-ID", sessionID)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{"error": err.Error()})
	}
	defer resp.Body.Close()
	for key, values := range resp.Header {
		for _, value := range values {
			c.Set(key, value)
		}
	}
	c.Status(resp.StatusCode)
	if strings.Contains(resp.Header.Get("Content-Type"), "application/json") || strings.Contains(resp.Header.Get("Content-Type"), "text/") {
		body, _ := io.ReadAll(resp.Body)
		return c.Send(body)
	}
	return c.SendStream(resp.Body)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func localString(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	return ""
}

func (p *HTTPProxy) copyRequestHeaders(dst http.Header, c *fiber.Ctx) {
	c.Request().Header.VisitAll(func(key, value []byte) {
		k := string(key)
		if strings.EqualFold(k, "Host") {
			return
		}
		dst.Set(k, string(value))
	})
}

func (p *HTTPProxy) targetURL(path string) (*url.URL, bool) {
	var prefix string
	switch {
	case strings.HasPrefix(path, "/api/v1/auth/"):
		prefix = "/api/v1/auth/"
	case strings.HasPrefix(path, "/api/v1/chat/"):
		prefix = "/api/v1/chat/"
	case strings.HasPrefix(path, "/api/v1/upload/"):
		prefix = "/api/v1/upload/"
	case strings.HasPrefix(path, "/api/v1/quiz/"):
		prefix = "/api/v1/quiz/"
	case strings.HasPrefix(path, "/api/v1/analytics/"):
		prefix = "/api/v1/analytics/"
	case strings.HasPrefix(path, "/api/v1/voice/"):
		prefix = "/api/v1/voice/"
	default:
		return nil, false
	}
	parsed, err := url.Parse(p.cfg.FastAPIBaseURL)
	if err != nil {
		return nil, false
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/") + path
	_ = prefix
	return parsed, true
}
