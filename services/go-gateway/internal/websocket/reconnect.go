package websocket

import "time"

type ReconnectSnapshot struct {
	SessionID    string
	UserID       string
	ConnectionID string
	RoomID       string
	RecoveredAt  time.Time
}

func (m *ConnectionManager) TryRecover(sessionID, userID string) (ReconnectSnapshot, bool) {
	state, ok := m.GetRecoveredState(sessionID)
	if !ok || state.UserID != userID {
		return ReconnectSnapshot{}, false
	}
	return ReconnectSnapshot{
		SessionID:    sessionID,
		UserID:       userID,
		ConnectionID: state.ConnectionID,
		RoomID:       state.RoomID,
		RecoveredAt:  time.Now().UTC(),
	}, true
}
