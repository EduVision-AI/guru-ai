package websocket

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"
	"time"

	gws "github.com/gorilla/websocket"
	"go.uber.org/zap"

	"guru-ai-gateway/internal/config"
	"guru-ai-gateway/internal/models"
	"guru-ai-gateway/internal/services"
	gwjwt "guru-ai-gateway/pkg/jwt"
)

type Client struct {
	Conn     *gws.Conn
	Hub      *Hub
	Redis    *services.RedisService
	Metrics  *services.MetricsService
	Log      *zap.Logger
	State    models.ConnectionState
	Send     chan []byte
	Done     chan struct{}
	closed   atomic.Bool
	lastSeen atomic.Int64
	cfg      *config.Config
	claims   *gwjwt.Claims
}

func NewClient(cfg *config.Config, hub *Hub, redisSvc *services.RedisService, metrics *services.MetricsService, log *zap.Logger, conn *gws.Conn, claims *gwjwt.Claims, sessionID, connectionID, deviceID, requestID string) *Client {
	now := time.Now().UTC()
	client := &Client{
		Conn:    conn,
		Hub:     hub,
		Redis:   redisSvc,
		Metrics: metrics,
		Log:     log,
		State: models.ConnectionState{
			UserID:       claims.UserID,
			Role:         claims.Role,
			SessionID:    sessionID,
			ConnectionID: connectionID,
			DeviceID:     deviceID,
			RequestID:    requestID,
			RoomID:       sessionID,
			ConnectedAt:  now,
			LastSeenAt:   now,
		},
		Send:   make(chan []byte, 256),
		Done:   make(chan struct{}),
		cfg:    cfg,
		claims: claims,
	}
	client.lastSeen.Store(now.UnixNano())
	return client
}

func (c *Client) Start(ctx context.Context) {
	go c.writePump(ctx)
	go c.readPump(ctx)
}

func (c *Client) Close() {
	if c.closed.CompareAndSwap(false, true) {
		_ = c.Conn.WriteMessage(gws.CloseMessage, gws.FormatCloseMessage(gws.CloseNormalClosure, "bye"))
		_ = c.Conn.Close()
		close(c.Done)
	}
}

func (c *Client) touch() {
	now := time.Now().UTC()
	c.State.LastSeenAt = now
	c.lastSeen.Store(now.UnixNano())
}

func (c *Client) readPump(ctx context.Context) {
	defer func() {
		c.Hub.Unregister(c)
		c.Close()
	}()
	c.Conn.SetReadLimit(c.cfg.WebSocketReadLimit)
	_ = c.Conn.SetReadDeadline(time.Now().Add(c.cfg.IdleTimeout))
	c.Conn.SetPongHandler(func(string) error {
		c.touch()
		return c.Conn.SetReadDeadline(time.Now().Add(c.cfg.IdleTimeout))
	})

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			return
		}
		c.touch()
		var envelope Envelope
		if err := json.Unmarshal(message, &envelope); err != nil {
			c.sendError("invalid payload", "invalid JSON")
			continue
		}
		switch envelope.Type {
		case MessageConnectionHB:
			c.sendAsync(MessageConnectionHB, HeartbeatPayload{At: time.Now().UTC().Format(time.RFC3339Nano)})
		case MessageRoomJoin:
			var payload JoinPayload
			_ = json.Unmarshal(envelope.Payload, &payload)
			roomID := strings.TrimSpace(payload.RoomID)
			if roomID == "" {
				roomID = c.State.SessionID
			}
			c.Hub.JoinRoom(c, roomID)
		case MessageRoomLeave:
			c.Hub.LeaveRoom(c)
		case MessageChatMessage:
			c.forwardClientMessage(ctx, envelope)
		default:
			c.sendError(string(envelope.Type), "unsupported message type")
		}
	}
}

func (c *Client) writePump(ctx context.Context) {
	ticker := time.NewTicker(c.cfg.HeartbeatInterval)
	defer func() {
		ticker.Stop()
		c.Close()
	}()
	for {
		select {
		case <-ctx.Done():
			return
		case <-c.Done:
			return
		case <-ticker.C:
			_ = c.Conn.WriteMessage(gws.PingMessage, []byte("ping"))
		case message, ok := <-c.Send:
			if !ok {
				return
			}
			_ = c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(gws.TextMessage, message); err != nil {
				return
			}
		}
	}
}

func (c *Client) sendAsync(messageType MessageType, payload any) {
	message, err := NewEnvelope(messageType, c, payload)
	if err != nil {
		return
	}
	select {
	case c.Send <- message:
	default:
		c.Close()
	}
}

func (c *Client) sendError(event string, message string) {
	payload := map[string]string{"event": event, "message": message}
	data, _ := NewEnvelope(MessageAIError, c, payload)
	select {
	case c.Send <- data:
	default:
		c.Close()
	}
}

func (c *Client) forwardClientMessage(ctx context.Context, envelope Envelope) {
	channel := "pubsub:chat:" + c.State.SessionID
	if envelope.SessionID != "" {
		channel = "pubsub:chat:" + envelope.SessionID
	}
	if len(envelope.Payload) == 0 {
		c.sendError(string(envelope.Type), "missing payload")
		return
	}
	clientEnvelope := Envelope{
		Type:         envelope.Type,
		Source:       "gateway",
		SessionID:    c.State.SessionID,
		RoomID:       c.State.RoomID,
		UserID:       c.State.UserID,
		Role:         c.State.Role,
		DeviceID:     c.State.DeviceID,
		ConnectionID: c.State.ConnectionID,
		RequestID:    c.State.RequestID,
		Timestamp:    time.Now().UTC(),
		Payload:      envelope.Payload,
	}
	data, err := json.Marshal(clientEnvelope)
	if err != nil {
		c.sendError(string(envelope.Type), err.Error())
		return
	}
	if err := c.Redis.Publish(ctx, channel, data); err != nil {
		c.sendError(string(envelope.Type), err.Error())
		return
	}
	c.Metrics.ObserveWebsocketMessage(string(envelope.Type), "inbound")
}

func (c *Client) IsStale(idleTimeout time.Duration) bool {
	lastSeen := time.Unix(0, c.lastSeen.Load())
	return time.Since(lastSeen) > idleTimeout
}

func (c *Client) RequestID() string { return c.State.RequestID }
