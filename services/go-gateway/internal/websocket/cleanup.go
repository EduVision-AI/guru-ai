package websocket

import (
	"context"
	"time"

	"go.uber.org/zap"

	"guru-ai-gateway/internal/config"
	"guru-ai-gateway/internal/services"
)

func StartCleanupLoop(ctx context.Context, cfg *config.Config, metrics *services.MetricsService, log *zap.Logger, hub *Hub, manager *ConnectionManager) {
	ticker := time.NewTicker(cfg.HeartbeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			manager.CleanupDisconnects()
			connections, rooms, users := manager.Stats()
			metrics.SetConnectionCounts(connections, rooms, users)
			for _, client := range manager.AllClients() {
				if client.IsStale(cfg.IdleTimeout) {
					log.Warn("stale websocket closed", zap.String("connection_id", client.State.ConnectionID), zap.String("session_id", client.State.SessionID))
					client.Close()
				}
			}
		}
	}
}
