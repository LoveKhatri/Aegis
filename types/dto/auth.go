package dto

import (
	"time"

	"github.com/LoveKhatri/aegis/types/common"
)

// SignUpRequestBody represents the signup request payload
type SignUpRequestBody struct {
	// FirstName string  `json:"first_name" binding:"required,min=2,max=50"`
	// LastName  *string `json:"last_name" binding:"omitempty,min=2,max=50"`
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

// LoginRequestBody represents the login request payload
type LoginRequestBody struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

// SessionCreate for creating new sessions
type SessionCreate struct {
	UserID     uint              `json:"user_id" binding:"required"`
	DeviceInfo common.DeviceInfo `json:"device_info" binding:"required"`
}

// SessionResponse for API responses
type SessionResponse struct {
	ID         uint              `json:"id"`
	Token      string            `json:"token"`
	FamilyID   string            `json:"family_id"`
	ExpiresAt  time.Time         `json:"expires_at"`
	LastUsedAt *time.Time        `json:"last_used_at,omitempty"`
	DeviceInfo common.DeviceInfo `json:"device_info"`
}

// SessionDetails contains complete session information
type SessionDetails struct {
	Session      *SessionResponse `json:"session"`
	RefreshToken string           `json:"refresh_token,omitempty"`
}

// Sessionbinding for session validation
type Sessionbinding struct {
	Token      string            `json:"token" binding:"required"`
	DeviceInfo common.DeviceInfo `json:"device_info" binding:"required"`
}
