package websocket

import (
	"sync"
	"time"

	"guru-ai-gateway/internal/config"
	"guru-ai-gateway/internal/models"
	"guru-ai-gateway/internal/services"
)

type ConnectionManager struct {
	mu               sync.RWMutex
	connections      map[string]*Client
	rooms            map[string]map[string]*Client
	users            map[string]map[string]*Client
	recentDisconnect map[string]models.ConnectionState
	reconnectTTL     time.Duration
	metrics          *services.MetricsService
}

func NewConnectionManager(cfg *config.Config, metrics *services.MetricsService) *ConnectionManager {
	return &ConnectionManager{
		connections:      make(map[string]*Client),
		rooms:            make(map[string]map[string]*Client),
		users:            make(map[string]map[string]*Client),
		recentDisconnect: make(map[string]models.ConnectionState),
		reconnectTTL:     cfg.ReconnectTTL,
		metrics:          metrics,
	}
}

func (m *ConnectionManager) Register(client *Client) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.connections[client.State.ConnectionID] = client
	if _, ok := m.users[client.State.UserID]; !ok {
		m.users[client.State.UserID] = make(map[string]*Client)
	}
	m.users[client.State.UserID][client.State.ConnectionID] = client
	m.metrics.SetConnectionCounts(len(m.connections), len(m.rooms), len(m.users))
}

func (m *ConnectionManager) Unregister(client *Client) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.connections, client.State.ConnectionID)
	if userRooms, ok := m.users[client.State.UserID]; ok {
		delete(userRooms, client.State.ConnectionID)
		if len(userRooms) == 0 {
			delete(m.users, client.State.UserID)
		}
	}
	if roomMembers, ok := m.rooms[client.State.RoomID]; ok {
		delete(roomMembers, client.State.ConnectionID)
		if len(roomMembers) == 0 {
			delete(m.rooms, client.State.RoomID)
		}
	}
	m.recentDisconnect[client.State.SessionID] = client.State
	m.metrics.SetConnectionCounts(len(m.connections), len(m.rooms), len(m.users))
}

func (m *ConnectionManager) JoinRoom(client *Client, roomID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	client.State.RoomID = roomID
	if _, ok := m.rooms[roomID]; !ok {
		m.rooms[roomID] = make(map[string]*Client)
	}
	m.rooms[roomID][client.State.ConnectionID] = client
	m.metrics.SetConnectionCounts(len(m.connections), len(m.rooms), len(m.users))
}

func (m *ConnectionManager) LeaveRoom(client *Client) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if roomMembers, ok := m.rooms[client.State.RoomID]; ok {
		delete(roomMembers, client.State.ConnectionID)
		if len(roomMembers) == 0 {
			delete(m.rooms, client.State.RoomID)
		}
	}
	client.State.RoomID = ""
	m.metrics.SetConnectionCounts(len(m.connections), len(m.rooms), len(m.users))
}

func (m *ConnectionManager) ConnectionsInRoom(roomID string) []*Client {
	m.mu.RLock()
	defer m.mu.RUnlock()
	roomMembers := m.rooms[roomID]
	clients := make([]*Client, 0, len(roomMembers))
	for _, client := range roomMembers {
		clients = append(clients, client)
	}
	return clients
}

func (m *ConnectionManager) ConnectionsByUser(userID string) []*Client {
	m.mu.RLock()
	defer m.mu.RUnlock()
	userConnections := m.users[userID]
	clients := make([]*Client, 0, len(userConnections))
	for _, client := range userConnections {
		clients = append(clients, client)
	}
	return clients
}

func (m *ConnectionManager) GetRecoveredState(sessionID string) (models.ConnectionState, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	state, ok := m.recentDisconnect[sessionID]
	if !ok {
		return models.ConnectionState{}, false
	}
	return state, true
}

func (m *ConnectionManager) MarkRecovered(sessionID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.recentDisconnect, sessionID)
}

func (m *ConnectionManager) CleanupDisconnects() {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	for sessionID, state := range m.recentDisconnect {
		if now.Sub(state.LastSeenAt) > m.reconnectTTL {
			delete(m.recentDisconnect, sessionID)
		}
	}
}

func (m *ConnectionManager) Stats() (connections int, rooms int, users int) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.connections), len(m.rooms), len(m.users)
}

func (m *ConnectionManager) AllClients() []*Client {
	m.mu.RLock()
	defer m.mu.RUnlock()
	clients := make([]*Client, 0, len(m.connections))
	for _, client := range m.connections {
		clients = append(clients, client)
	}
	return clients
}
