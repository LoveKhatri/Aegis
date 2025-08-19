package dto

import "time"

// SessionCache represents the structure of cached session data
type SessionCache struct {
	UserID    uint      `json:"user_id"`
	Status    string    `json:"status"`
	DeviceID  string    `json:"device_id"`
	ExpiresAt time.Time `json:"expires_at"`
}
