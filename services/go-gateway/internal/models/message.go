package models

import "time"

type Message struct {
	Type       string    `json:"type"`
	Source     string    `json:"source"`
	SessionID  string    `json:"session_id,omitempty"`
	UserID     string    `json:"user_id,omitempty"`
	RoomID     string    `json:"room_id,omitempty"`
	Connection string    `json:"connection_id,omitempty"`
	RequestID  string    `json:"request_id,omitempty"`
	Payload    []byte    `json:"payload,omitempty"`
	Timestamp  time.Time `json:"timestamp"`
	Error      string    `json:"error,omitempty"`
}
