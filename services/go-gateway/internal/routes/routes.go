package routes

import (
	"context"

	"github.com/gofiber/adaptor/v2"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"guru-ai-gateway/internal/config"
	"guru-ai-gateway/internal/middleware"
	"guru-ai-gateway/internal/proxy"
	"guru-ai-gateway/internal/services"
	ws "guru-ai-gateway/internal/websocket"
)

type Deps struct {
	Config  *config.Config
	Logger  *zap.Logger
	Redis   *services.RedisService
	JWT     *services.JWTService
	Metrics *services.MetricsService
	Health  *services.HealthService
}

func Register(app *fiber.App, deps Deps) {
	manager := ws.NewConnectionManager(deps.Config, deps.Metrics)
	hub := ws.NewHub(deps.Config, deps.Redis, deps.Metrics, deps.Logger, manager)
	deps.Health.AttachHub(manager)
	wsHandler := ws.NewHandler(deps.Config, deps.JWT, deps.Redis, deps.Metrics, deps.Logger, hub, manager)
	redisSubscriber := ws.NewRedisSubscriber(deps.Config, deps.Redis, deps.Metrics, deps.Logger, hub, manager)
	go redisSubscriber.Run(context.Background())
	go ws.StartCleanupLoop(context.Background(), deps.Config, deps.Metrics, deps.Logger, hub, manager)

	app.Use(middleware.RequestID(deps.Config))
	app.Use(middleware.Recovery(deps.Logger))
	app.Use(middleware.SecureHeaders())
	app.Use(middleware.CORS(deps.Config.AllowedOrigins))
	app.Use(middleware.Logger(deps.Logger, deps.Metrics))
	app.Use(middleware.Auth(deps.JWT))
	app.Use(middleware.RateLimit(deps.Config, deps.Redis, deps.Metrics, deps.Logger))

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"service": deps.Config.AppName, "status": "ok"})
	})

	app.Get(deps.Config.HealthPath, func(c *fiber.Ctx) error {
		return c.JSON(deps.Health.Check(context.Background()))
	})
	app.Get(deps.Config.MetricsPath, adaptor.HTTPHandler(deps.Metrics.Handler()))

	app.All("/api/v1/auth/*", proxy.NewHTTPProxy(deps.Config, deps.Redis, deps.Logger).Handler)
	app.All("/api/v1/chat/*", proxy.NewHTTPProxy(deps.Config, deps.Redis, deps.Logger).Handler)
	app.All("/api/v1/upload/*", proxy.NewHTTPProxy(deps.Config, deps.Redis, deps.Logger).Handler)
	app.All("/api/v1/quiz/*", proxy.NewHTTPProxy(deps.Config, deps.Redis, deps.Logger).Handler)
	app.All("/api/v1/analytics/*", proxy.NewHTTPProxy(deps.Config, deps.Redis, deps.Logger).Handler)
	app.All("/api/v1/voice/*", proxy.NewHTTPProxy(deps.Config, deps.Redis, deps.Logger).Handler)

	app.Get("/ws/chat/:session_id", adaptor.HTTPHandlerFunc(wsHandler.HandleHTTP))
}
