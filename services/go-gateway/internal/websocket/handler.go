package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	gws "github.com/gorilla/websocket"
	"go.uber.org/zap"

	"guru-ai-gateway/internal/config"
	"guru-ai-gateway/internal/services"
	gwjwt "guru-ai-gateway/pkg/jwt"
	"guru-ai-gateway/pkg/utils"
)

type Handler struct {
	cfg      *config.Config
	jwt      *services.JWTService
	redis    *services.RedisService
	metrics  *services.MetricsService
	log      *zap.Logger
	hub      *Hub
	manager  *ConnectionManager
	upgrader gws.Upgrader
}

func NewHandler(cfg *config.Config, jwtSvc *services.JWTService, redisSvc *services.RedisService, metrics *services.MetricsService, log *zap.Logger, hub *Hub, manager *ConnectionManager) *Handler {
	return &Handler{
		cfg:     cfg,
		jwt:     jwtSvc,
		redis:   redisSvc,
		metrics: metrics,
		log:     log,
		hub:     hub,
		manager: manager,
		upgrader: gws.Upgrader{
			ReadBufferSize:    1024,
			WriteBufferSize:   1024,
			EnableCompression: true,
			CheckOrigin: func(r *http.Request) bool {
				if !cfg.OriginCheck {
					return true
				}
				origin := strings.TrimSpace(r.Header.Get("Origin"))
				if origin == "" {
					return true
				}
				for _, allowed := range cfg.AllowedOrigins {
					if origin == allowed {
						return true
					}
				}
				return false
			},
		},
	}
}

func (h *Handler) HandleHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if h.upgrader.CheckOrigin != nil && !h.upgrader.CheckOrigin(r) {
		h.writeError(w, http.StatusForbidden, "origin not allowed")
		return
	}
	if !h.allowWebsocketHandshake(ctx, r) {
		h.writeError(w, http.StatusTooManyRequests, "rate limit exceeded")
		return
	}
	claims, err := h.authenticate(ctx, r)
	if err != nil {
		h.writeError(w, http.StatusUnauthorized, err.Error())
		return
	}
	sessionID := sessionIDFromRequest(r)
	if sessionID == "" {
		h.writeError(w, http.StatusBadRequest, "missing session_id")
		return
	}
	deviceID := strings.TrimSpace(firstNonEmpty(r.Header.Get("X-Device-ID"), r.URL.Query().Get("device_id"), r.Header.Get("Sec-WebSocket-Key")))
	requestID := firstNonEmpty(r.Header.Get(h.cfg.RequestIDHeader), uuid.NewString())
	connectionID := utils.NewID()

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.log.Warn("websocket upgrade failed", zap.Error(err), zap.String("request_id", requestID))
		return
	}

	client := NewClient(h.cfg, h.hub, h.redis, h.metrics, h.log, conn, claims, sessionID, connectionID, deviceID, requestID)
	if recovered, ok := h.manager.TryRecover(sessionID, claims.UserID); ok {
		client.State.Recovered = true
		client.State.RoomID = recovered.RoomID
	}
	h.hub.Register(client)
	h.manager.MarkRecovered(sessionID)
	client.Start(ctx)
	client.sendAsync(MessageConnectionInit, map[string]any{
		"message":       "connection established",
		"session_id":    client.State.SessionID,
		"connection_id": client.State.ConnectionID,
		"request_id":    client.State.RequestID,
		"user_id":       client.State.UserID,
		"role":          client.State.Role,
		"recovered":     client.State.Recovered,
	})
	if client.State.RoomID == "" {
		h.hub.JoinRoom(client, client.State.SessionID)
	}
	go h.publishPresence(client, "online")
	<-client.Done
	h.publishPresence(client, "offline")
	h.hub.Unregister(client)
}

func (h *Handler) authenticate(ctx context.Context, r *http.Request) (*gwjwt.Claims, error) {
	token := services.ExtractBearerToken(headerMap(r.Header), r.URL.Query().Get("token"))
	return h.jwt.ValidateToken(ctx, token)
}

func (h *Handler) allowWebsocketHandshake(ctx context.Context, r *http.Request) bool {
	category := "anonymous"
	if strings.Contains(r.URL.Path, "/ws/chat") {
		category = "chat"
	}
	limit := h.cfg.AnonymousLimit
	if category == "chat" {
		limit = h.cfg.ChatLimit
	}
	identity := r.RemoteAddr
	if userID := strings.TrimSpace(r.URL.Query().Get("user_id")); userID != "" {
		identity = userID + ":" + identity
	}
	allowed, _, err := h.redis.AllowSlidingWindow(ctx, fmt.Sprintf("ratelimit:%s:%s", category, identity), limit, h.cfg.RateLimitWindow, utils.NewID())
	if err != nil {
		return true
	}
	return allowed
}

func (h *Handler) publishPresence(client *Client, state string) {
	payload := map[string]any{
		"user_id":       client.State.UserID,
		"session_id":    client.State.SessionID,
		"connection_id": client.State.ConnectionID,
		"room_id":       client.State.RoomID,
		"status":        state,
		"request_id":    client.State.RequestID,
	}
	if data, err := NewEnvelope(MessagePresenceUpdate, client, payload); err == nil {
		_ = h.hub.Publish(context.Background(), "pubsub:analytics:"+client.State.UserID, data)
	}
}

func (h *Handler) writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func sessionIDFromRequest(r *http.Request) string {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) == 0 {
		return ""
	}
	return parts[len(parts)-1]
}

func headerMap(header http.Header) map[string][]string {
	return header
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
