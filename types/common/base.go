package common

import "time"

// DeviceInfo represents common device information
type DeviceInfo struct {
	UserAgent      string    `json:"user_agent" gorm:"size:255"`
	ClientIP       string    `json:"client_ip" gorm:"size:45"`
	DeviceID       string    `json:"device_id" gorm:"size:100"`
	AcceptLanguage string    `json:"accept_language" gorm:"size:50"`
	LastIPs        []string  `json:"last_ips" gorm:"type:json;serializer:json"`
	Location       *string   `json:"location,omitempty" gorm:"size:100"`
	LastActive     time.Time `json:"last_active"`
}

// SessionEvent represents different session-related events
type SessionEvent string

// SessionStatus represents the current state of a session
type SessionStatus string

type QueryOptions struct {
	Select       []string
	Exclude      []string
	WithAuth     bool
	Associations []string
}
