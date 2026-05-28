package websocket

import (
	"encoding/json"
	"time"
)

type MessageType string

const (
	MessageConnectionInit  MessageType = "connection:init"
	MessageConnectionHB    MessageType = "connection:heartbeat"
	MessageConnectionClose MessageType = "connection:disconnect"
	MessageChatMessage     MessageType = "chat:message"
	MessageChatStream      MessageType = "chat:stream"
	MessageAIToken         MessageType = "ai:token"
	MessageAIStreamEnd     MessageType = "ai:stream:end"
	MessageAIError         MessageType = "ai:error"
	MessageRoomJoin        MessageType = "room:join"
	MessageRoomLeave       MessageType = "room:leave"
	MessagePresenceUpdate  MessageType = "presence:update"
)

type Envelope struct {
	Type         MessageType     `json:"type"`
	Source       string          `json:"source,omitempty"`
	SessionID    string          `json:"session_id,omitempty"`
	RoomID       string          `json:"room_id,omitempty"`
	UserID       string          `json:"user_id,omitempty"`
	Role         string          `json:"role,omitempty"`
	DeviceID     string          `json:"device_id,omitempty"`
	ConnectionID string          `json:"connection_id,omitempty"`
	RequestID    string          `json:"request_id,omitempty"`
	Timestamp    time.Time       `json:"timestamp,omitempty"`
	Error        string          `json:"error,omitempty"`
	Payload      json.RawMessage `json:"payload,omitempty"`
}

type ChatPayload struct {
	Message string `json:"message"`
	RoomID  string `json:"room_id,omitempty"`
	Stream  bool   `json:"stream,omitempty"`
}

type JoinPayload struct {
	RoomID string `json:"room_id"`
}

type HeartbeatPayload struct {
	At string `json:"at,omitempty"`
}

func NewEnvelope(messageType MessageType, client *Client, payload any) ([]byte, error) {
	encodedPayload, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return json.Marshal(Envelope{
		Type:         messageType,
		Source:       "gateway",
		SessionID:    client.State.SessionID,
		RoomID:       client.State.RoomID,
		UserID:       client.State.UserID,
		Role:         client.State.Role,
		DeviceID:     client.State.DeviceID,
		ConnectionID: client.State.ConnectionID,
		RequestID:    client.State.RequestID,
		Timestamp:    time.Now().UTC(),
		Payload:      encodedPayload,
	})
}

func DecodeEnvelope(data []byte) (Envelope, error) {
	var envelope Envelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		return envelope, err
	}
	return envelope, nil
}
