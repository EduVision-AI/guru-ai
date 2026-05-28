package models

import "time"

type ConnectionState struct {
	UserID       string    `json:"user_id"`
	Role         string    `json:"role"`
	SessionID    string    `json:"session_id"`
	ConnectionID string    `json:"connection_id"`
	DeviceID     string    `json:"device_id"`
	RequestID    string    `json:"request_id"`
	RoomID       string    `json:"room_id"`
	RemoteAddr   string    `json:"remote_addr"`
	ConnectedAt  time.Time `json:"connected_at"`
	LastSeenAt   time.Time `json:"last_seen_at"`
	Recovered    bool      `json:"recovered"`
}
