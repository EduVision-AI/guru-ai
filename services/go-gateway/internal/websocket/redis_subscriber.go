package websocket

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	redisclient "github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"guru-ai-gateway/internal/config"
	"guru-ai-gateway/internal/services"
)

type RedisSubscriber struct {
	cfg     *config.Config
	redis   *services.RedisService
	metrics *services.MetricsService
	log     *zap.Logger
	hub     *Hub
	manager *ConnectionManager
}

func NewRedisSubscriber(cfg *config.Config, redisSvc *services.RedisService, metrics *services.MetricsService, log *zap.Logger, hub *Hub, manager *ConnectionManager) *RedisSubscriber {
	return &RedisSubscriber{cfg: cfg, redis: redisSvc, metrics: metrics, log: log, hub: hub, manager: manager}
}

func (s *RedisSubscriber) Run(ctx context.Context) {
	pubsub := s.redis.PSubscribe(ctx, "pubsub:chat:*", "pubsub:voice:*", "pubsub:analytics:*")
	defer pubsub.Close()
	ch := pubsub.Channel(redisclient.WithChannelSize(1024))
	for {
		select {
		case <-ctx.Done():
			return
		case message, ok := <-ch:
			if !ok {
				return
			}
			go s.handle(message)
		}
	}
}

func (s *RedisSubscriber) handle(message *redisclient.Message) {
	channel := message.Channel
	if strings.Contains(message.Payload, `"source":"gateway"`) && strings.Contains(message.Payload, `"type":"chat:message"`) {
		return
	}
	envelope, err := decodePublishedEnvelope([]byte(message.Payload))
	if err != nil {
		envelope = Envelope{Type: MessageAIToken, Source: "fastapi", Timestamp: time.Now().UTC(), Payload: json.RawMessage(message.Payload)}
	}
	switch {
	case strings.HasPrefix(channel, "pubsub:chat:") || strings.HasPrefix(channel, "pubsub:voice:"):
		roomID := strings.TrimPrefix(strings.TrimPrefix(channel, "pubsub:chat:"), "pubsub:voice:")
		if envelope.Type == MessageChatMessage {
			return
		}
		if payload, err := json.Marshal(envelope); err == nil {
			_ = s.hub.BroadcastToRoom(roomID, payload)
		}
	case strings.HasPrefix(channel, "pubsub:analytics:"):
		userID := strings.TrimPrefix(channel, "pubsub:analytics:")
		if payload, err := json.Marshal(envelope); err == nil {
			_ = s.hub.BroadcastToUser(userID, payload)
		}
	}
	s.metrics.ObserveWebsocketMessage(string(envelope.Type), "outbound")
}

func decodePublishedEnvelope(data []byte) (Envelope, error) {
	var envelope Envelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		return envelope, err
	}
	return envelope, nil
}
