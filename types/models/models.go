package models

import (
	"time"

	"github.com/LoveKhatri/aegis/types/common"
	"gorm.io/gorm"
)

// User represents the database model for users
type User struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	FirstName     string     `gorm:"size:100;not null" json:"first_name" binding:"required"`
	LastName      *string    `gorm:"size:100" json:"last_name"`
	UserName      string     `gorm:"unique;uniqueIndex;size:100;not null" json:"user_name" binding:"required"`
	Email         string     `gorm:"uniqueIndex;size:100;not null" json:"email" binding:"required,email"`
	EmailVerified *time.Time `json:"email_verified"`
	Password      string     `gorm:"size:255;not null" json:"password" binding:"required"`
	ImageURL      *string    `json:"image_url"`
	LoginAttempts int        `json:"login_attempts"`
	LastLogin     time.Time  `json:"last_login"`

	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`

	// Relations
	Accounts []Account `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;" json:"accounts,omitempty"`
	Sessions []Session `gorm:"foreignKey:UserID" json:"sessions,omitempty"`
}

// Account represents third-party authentication accounts
type Account struct {
	ID                uint                    `gorm:"primaryKey" json:"id"`
	UserID            uint                    `gorm:"not null;index" json:"user_id"`
	Provider          string                  `gorm:"not null" json:"provider"`
	ProviderAccountId string                  `gorm:"not null" json:"provider_account_id"`
	RefreshToken      *string                 `json:"-"`
	AccessToken       *string                 `json:"-"`
	ExpiresAt         *time.Time              `json:"expires_at"`
	TokenType         *string                 `json:"token_type"`
	Scope             *string                 `json:"scope"`
	IdToken           *string                 `json:"-"`
	AvatarURL         *string                 `json:"avatar_url"`
	Metadata          *map[string]interface{} `gorm:"type:json" json:"metadata"`

	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`
}

// Session represents an active user session
type Session struct {
	ID                uint                 `gorm:"primaryKey" json:"id"`
	UserID            uint                 `gorm:"not null;index" json:"user_id"`
	Token             string               `gorm:"size:255;not null;uniqueIndex" json:"-"`
	FamilyID          string               `gorm:"size:100;not null;index" json:"family_id"`
	Status            common.SessionStatus `gorm:"size:20;not null;default:'active'" json:"status"`
	common.DeviceInfo `gorm:"embedded"`
	ExpiresAt         time.Time  `gorm:"not null;index" json:"expires_at"`
	LastUsedAt        *time.Time `json:"last_used_at"`

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Relations
	User         *User         `gorm:"foreignKey:UserID" json:"user,omitempty"`
	RefreshToken *RefreshToken `gorm:"foreignKey:SessionID" json:"refresh_token,omitempty"`
}

// RefreshToken for session renewal
type RefreshToken struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	UserID    uint       `gorm:"not null;index" json:"user_id"`
	SessionID uint       `gorm:"not null;index" json:"session_id"`
	Token     string     `gorm:"size:255;not null;uniqueIndex" json:"-"`
	FamilyID  string     `gorm:"size:100;not null;index" json:"family_id"`
	IsUsed    bool       `gorm:"not null;default:false" json:"is_used"`
	UsedAt    *time.Time `json:"used_at"`
	RevokedAt *time.Time `json:"revoked_at"`
	ExpiresAt time.Time  `gorm:"not null;index" json:"expires_at"`

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// SessionEvent for audit logging
type SessionEvent struct {
	ID                uint                `gorm:"primaryKey" json:"id"`
	UserID            uint                `gorm:"not null;index" json:"user_id"`
	SessionID         uint                `gorm:"not null;index" json:"session_id"`
	EventType         common.SessionEvent `gorm:"size:20;not null" json:"event_type"`
	common.DeviceInfo `gorm:"embedded"`
	Description       string `gorm:"size:255" json:"description"`

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// SecurityEvent represents a security-related event for audit trails
type SecurityEvent struct {
	ID          uint              `gorm:"primaryKey"`
	UserID      uint              `gorm:"not null;index"`
	SessionID   *uint             `gorm:"index"`
	EventType   string            `gorm:"size:50;not null;index"`
	Description string            `gorm:"size:255"`
	DeviceInfo  common.DeviceInfo `gorm:"embedded;embeddedPrefix:device_"`
	CreatedAt   time.Time
}
