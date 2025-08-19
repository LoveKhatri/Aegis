package constants

import (
	"time"

	"github.com/LoveKhatri/aegis/types/common"
)

const (
	SessionStatusActive  common.SessionStatus = "active"
	SessionStatusExpired common.SessionStatus = "expired"
	SessionStatusRevoked common.SessionStatus = "revoked"
	SessionStatusBlocked common.SessionStatus = "blocked"
)

const (
	SessionEventLogin         common.SessionEvent = "login"
	SessionEventLogout        common.SessionEvent = "logout"
	SessionEventRefresh       common.SessionEvent = "refresh"
	SessionEventRevoked       common.SessionEvent = "revoked"
	SessionEventBlocked       common.SessionEvent = "blocked"
	SessionEventPasswordReset common.SessionEvent = "password_reset"
)

// Session durations
const (
	SessionDuration   = time.Hour
	RefreshDuration   = time.Hour * 24 * 30 // 30 days
	MaxActiveSessions = 5
)

// Session limits
const (
	MaxLoginAttempts   = 5
	LoginAttemptWindow = time.Minute * 15
	MaxIPChanges       = 2
	IPChangeWindow     = time.Minute * 5
	MaxDeviceSessions  = 3
	MaxUserSessions    = 5
)

// Security events
const (
	SecurityEventSuspiciousIP   = "suspicious_ip"
	SecurityEventPasswordReset  = "password_reset"
	SecurityEventForceLogout    = "force_logout"
	SecurityEventTokenRefresh   = "token_refresh"
	SecurityEventDeviceMismatch = "device_mismatch"
	SecurityEventTokenReuse     = "token_reuse"
	SecurityEventInvalidToken   = "invalid_token"
	SecurityEventSessionRevoked = "session_revoked"
	SecurityEventLoginAttempt   = "login_attempt"
	SecurityEventPasswordChange = "password_change"
	SecurityEventIPChange       = "ip_change"
	SecurityEventDeviceChange   = "device_change"
	SecurityEventSuspiciousAuth = "suspicious_auth"
)
