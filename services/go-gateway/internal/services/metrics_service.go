package services

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"guru-ai-gateway/internal/config"
)

type MetricsService struct {
	Registry             *prometheus.Registry
	RequestsTotal        *prometheus.CounterVec
	RequestDuration      *prometheus.HistogramVec
	WebsocketMessages    *prometheus.CounterVec
	WebsocketConnections prometheus.Gauge
	ActiveRooms          prometheus.Gauge
	ActiveUsers          prometheus.Gauge
	RateLimitBlocked     *prometheus.CounterVec
	StartTime            time.Time
}

func NewMetricsService(cfg *config.Config) *MetricsService {
	registry := prometheus.NewRegistry()
	service := &MetricsService{
		Registry: registry,
		RequestsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "guru_ai_gateway_requests_total",
			Help: "Total HTTP requests handled by the gateway.",
		}, []string{"route", "method", "status"}),
		RequestDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "guru_ai_gateway_request_duration_seconds",
			Help:    "HTTP request latency.",
			Buckets: prometheus.DefBuckets,
		}, []string{"route", "method"}),
		WebsocketMessages: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "guru_ai_gateway_ws_messages_total",
			Help: "WebSocket messages forwarded or processed.",
		}, []string{"type", "direction"}),
		WebsocketConnections: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "guru_ai_gateway_ws_connections_active",
			Help: "Current active websocket connections.",
		}),
		ActiveRooms: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "guru_ai_gateway_rooms_active",
			Help: "Current active websocket rooms.",
		}),
		ActiveUsers: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "guru_ai_gateway_users_active",
			Help: "Current active websocket users.",
		}),
		RateLimitBlocked: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "guru_ai_gateway_rate_limit_blocked_total",
			Help: "Blocked requests by rate limit category.",
		}, []string{"category"}),
		StartTime: time.Now(),
	}
	registry.MustRegister(service.RequestsTotal)
	registry.MustRegister(service.RequestDuration)
	registry.MustRegister(service.WebsocketMessages)
	registry.MustRegister(service.WebsocketConnections)
	registry.MustRegister(service.ActiveRooms)
	registry.MustRegister(service.ActiveUsers)
	registry.MustRegister(service.RateLimitBlocked)
	registry.MustRegister(prometheus.NewGoCollector())
	registry.MustRegister(prometheus.NewProcessCollector(prometheus.ProcessCollectorOpts{}))
	_ = cfg
	return service
}

func (m *MetricsService) Handler() http.Handler {
	return promhttp.HandlerFor(m.Registry, promhttp.HandlerOpts{})
}

func (m *MetricsService) ObserveRequest(route, method string, status int, duration time.Duration) {
	m.RequestsTotal.WithLabelValues(route, method, strconv.Itoa(status)).Inc()
	m.RequestDuration.WithLabelValues(route, method).Observe(duration.Seconds())
}

func (m *MetricsService) ObserveWebsocketMessage(messageType, direction string) {
	m.WebsocketMessages.WithLabelValues(messageType, direction).Inc()
}

func (m *MetricsService) SetConnectionCounts(connections, rooms, users int) {
	m.WebsocketConnections.Set(float64(connections))
	m.ActiveRooms.Set(float64(rooms))
	m.ActiveUsers.Set(float64(users))
}

func (m *MetricsService) BlockRateLimit(category string) {
	m.RateLimitBlocked.WithLabelValues(category).Inc()
}
