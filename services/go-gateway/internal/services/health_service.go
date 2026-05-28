package services

import (
	"context"
	"net/http"
	"runtime"
	"time"

	"guru-ai-gateway/internal/config"
)

type HubStats interface {
	Stats() (connections int, rooms int, users int)
}

type HealthService struct {
	cfg        *config.Config
	redis      *RedisService
	metrics    *MetricsService
	hub        HubStats
	httpClient *http.Client
	startedAt  time.Time
}

type HealthReport struct {
	Status            string    `json:"status"`
	Redis             bool      `json:"redis"`
	FastAPI           bool      `json:"fastapi"`
	HubHealthy        bool      `json:"hub_healthy"`
	ActiveConnections int       `json:"active_connections"`
	ActiveRooms       int       `json:"active_rooms"`
	ActiveUsers       int       `json:"active_users"`
	MemoryBytes       uint64    `json:"memory_bytes"`
	UptimeSeconds     float64   `json:"uptime_seconds"`
	Timestamp         time.Time `json:"timestamp"`
}

func NewHealthService(cfg *config.Config, redisSvc *RedisService, metrics *MetricsService) *HealthService {
	return &HealthService{
		cfg:        cfg,
		redis:      redisSvc,
		metrics:    metrics,
		httpClient: &http.Client{Timeout: cfg.ProxyTimeout},
		startedAt:  time.Now(),
	}
}

func (h *HealthService) AttachHub(hub HubStats) {
	h.hub = hub
}

func (h *HealthService) Check(ctx context.Context) HealthReport {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	redisHealthy := h.redis.Ping(ctx) == nil
	fastapiHealthy := false
	if req, err := http.NewRequestWithContext(ctx, http.MethodGet, h.cfg.FastAPIBaseURL+"/health", nil); err == nil {
		if resp, err := h.httpClient.Do(req); err == nil {
			fastapiHealthy = resp.StatusCode < 500
			_ = resp.Body.Close()
		}
	}

	connections, rooms, users := 0, 0, 0
	if h.hub != nil {
		connections, rooms, users = h.hub.Stats()
	}
	h.metrics.SetConnectionCounts(connections, rooms, users)
	status := "healthy"
	if !redisHealthy || !fastapiHealthy {
		status = "degraded"
	}
	return HealthReport{
		Status:            status,
		Redis:             redisHealthy,
		FastAPI:           fastapiHealthy,
		HubHealthy:        h.hub != nil,
		ActiveConnections: connections,
		ActiveRooms:       rooms,
		ActiveUsers:       users,
		MemoryBytes:       mem.Alloc,
		UptimeSeconds:     time.Since(h.startedAt).Seconds(),
		Timestamp:         time.Now().UTC(),
	}
}
