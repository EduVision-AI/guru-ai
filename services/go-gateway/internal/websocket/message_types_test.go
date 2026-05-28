package websocket

import (
	"testing"
	"time"

	"guru-ai-gateway/internal/models"
)

func TestNewEnvelope(t *testing.T) {
	client := &Client{
		State: models.ConnectionState{SessionID: "session-1", RoomID: "room-1", UserID: "user-1", Role: "student", ConnectionID: "conn-1", RequestID: "req-1"},
	}
	data, err := NewEnvelope(MessageRoomJoin, client, JoinPayload{RoomID: "room-1"})
	if err != nil {
		t.Fatalf("expected envelope to marshal: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("expected envelope payload")
	}
}

func TestHeartbeatDue(t *testing.T) {
	if !HeartbeatDue(time.Now().Add(-10*time.Minute), 5*time.Minute) {
		t.Fatal("expected stale heartbeat")
	}
}
