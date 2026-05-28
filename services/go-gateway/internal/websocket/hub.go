package websocket

import (
	"context"
	"sync"

	"go.uber.org/zap"

	"guru-ai-gateway/internal/config"
	"guru-ai-gateway/internal/services"
)

type Hub struct {
	cfg     *config.Config
	redis   *services.RedisService
	metrics *services.MetricsService
	log     *zap.Logger
	manager *ConnectionManager
	mu      sync.RWMutex
}

func NewHub(cfg *config.Config, redisSvc *services.RedisService, metrics *services.MetricsService, log *zap.Logger, manager *ConnectionManager) *Hub {
	return &Hub{cfg: cfg, redis: redisSvc, metrics: metrics, log: log, manager: manager}
}

func (h *Hub) Register(client *Client) {
	h.manager.Register(client)
	connections, rooms, users := h.manager.Stats()
	h.metrics.SetConnectionCounts(connections, rooms, users)
}

func (h *Hub) Unregister(client *Client) {
	h.manager.Unregister(client)
	connections, rooms, users := h.manager.Stats()
	h.metrics.SetConnectionCounts(connections, rooms, users)
}

func (h *Hub) JoinRoom(client *Client, roomID string) {
	h.manager.JoinRoom(client, roomID)
	if payload, err := NewEnvelope(MessageRoomJoin, client, JoinPayload{RoomID: roomID}); err == nil {
		_ = h.BroadcastToRoom(roomID, payload)
	}
}

func (h *Hub) LeaveRoom(client *Client) {
	roomID := client.State.RoomID
	h.manager.LeaveRoom(client)
	if roomID != "" {
		if payload, err := NewEnvelope(MessageRoomLeave, client, JoinPayload{RoomID: roomID}); err == nil {
			_ = h.BroadcastToRoom(roomID, payload)
		}
	}
}

func (h *Hub) BroadcastToRoom(roomID string, payload []byte) error {
	for _, client := range h.manager.ConnectionsInRoom(roomID) {
		select {
		case client.Send <- payload:
		default:
			go client.Close()
		}
	}
	return nil
}

func (h *Hub) BroadcastToUser(userID string, payload []byte) error {
	for _, client := range h.manager.ConnectionsByUser(userID) {
		select {
		case client.Send <- payload:
		default:
			go client.Close()
		}
	}
	return nil
}

func (h *Hub) Publish(ctx context.Context, channel string, payload []byte) error {
	return h.redis.Publish(ctx, channel, payload)
}

func (h *Hub) Stats() (connections int, rooms int, users int) {
	return h.manager.Stats()
}
