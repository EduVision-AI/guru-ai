package websocket

import "time"

func HeartbeatDue(lastSeen time.Time, timeout time.Duration) bool {
	return time.Since(lastSeen) > timeout
}
