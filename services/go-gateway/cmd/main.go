package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"guru-ai-gateway/internal/config"
	"guru-ai-gateway/internal/routes"
	"guru-ai-gateway/internal/services"
	pkglogger "guru-ai-gateway/pkg/logger"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(runHealthcheck())
	}

	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log, err := pkglogger.New(cfg.Environment)
	if err != nil {
		panic(err)
	}
	defer func() { _ = log.Sync() }()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	redisService, err := services.NewRedisService(ctx, cfg)
	if err != nil {
		log.Fatal("redis init failed", zap.Error(err))
	}
	defer func() { _ = redisService.Close() }()

	metricsService := services.NewMetricsService(cfg)
	jwtService := services.NewJWTService(cfg, redisService, log)
	healthService := services.NewHealthService(cfg, redisService, metricsService)

	app := fiber.New(fiber.Config{
		AppName:               cfg.AppName,
		BodyLimit:             cfg.BodyLimit,
		DisableStartupMessage: true,
		ReadTimeout:           cfg.ReadTimeout,
		WriteTimeout:          cfg.WriteTimeout,
		IdleTimeout:           cfg.IdleTimeout,
		CaseSensitive:         true,
		StrictRouting:         true,
		Immutable:             true,
		EnablePrintRoutes:     false,
		ServerHeader:          cfg.AppName,
	})

	deps := routes.Deps{
		Config:  cfg,
		Logger:  log,
		Redis:   redisService,
		JWT:     jwtService,
		Metrics: metricsService,
		Health:  healthService,
	}
	routes.Register(app, deps)

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		_ = app.ShutdownWithContext(shutdownCtx)
	}()

	if err := app.Listen(":" + cfg.HTTPPort); err != nil {
		log.Fatal("server failed", zap.Error(err))
	}
}

func runHealthcheck() int {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://127.0.0.1:8080/health")
	if err != nil {
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return 0
	}
	return 1
}
