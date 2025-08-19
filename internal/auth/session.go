package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/LoveKhatri/aegis/internal/services/postgres"
	"github.com/LoveKhatri/aegis/internal/services/redis"
	"github.com/LoveKhatri/aegis/pkg/logger"
	"github.com/LoveKhatri/aegis/types/common"
	"github.com/LoveKhatri/aegis/types/constants"
	"github.com/LoveKhatri/aegis/types/dto"
	"github.com/LoveKhatri/aegis/types/models"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

var ctx = context.Background()

func createSession(input dto.SessionCreate) (*dto.SessionDetails, error) {
	tx := postgres.Client.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Generate tokens and family ID
	sessionToken := uuid.New().String()
	refreshToken := uuid.New().String()
	familyID := uuid.New().String()

	// Create session
	session := &models.Session{
		UserID:     input.UserID,
		Token:      sessionToken,
		FamilyID:   familyID,
		Status:     constants.SessionStatusActive,
		DeviceInfo: input.DeviceInfo,
		ExpiresAt:  time.Now().Add(constants.SessionDuration),
	}

	if err := tx.Create(session).Error; err != nil {
		logger.Error("Failed to create session",
			zap.Error(err),
			zap.Uint("user_id", input.UserID),
		)
		tx.Rollback()
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	// Create session response
	sessionResponse := &dto.SessionResponse{
		ID:         session.ID,
		Token:      session.Token,
		FamilyID:   session.FamilyID,
		ExpiresAt:  session.ExpiresAt,
		LastUsedAt: session.LastUsedAt,
		DeviceInfo: session.DeviceInfo,
	}

	// Create refresh token
	refresh := &models.RefreshToken{
		UserID:    input.UserID,
		SessionID: session.ID,
		Token:     refreshToken,
		FamilyID:  familyID,
		ExpiresAt: time.Now().Add(constants.RefreshDuration),
	}

	if err := tx.Create(refresh).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to create refresh token: %w", err)
	}

	// Log session event
	event := &models.SessionEvent{
		UserID:     input.UserID,
		SessionID:  session.ID,
		EventType:  constants.SessionEventLogin,
		DeviceInfo: input.DeviceInfo,
	}

	if err := tx.Create(event).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to log session event: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Cache session
	if err := cacheSession(session); err != nil {
		logger.Error("Failed to cache session", zap.Error(err))
	}

	logger.Info("Session created successfully",
		zap.Uint("user_id", input.UserID),
		zap.Uint("session_id", session.ID),
		zap.String("family_id", familyID),
		zap.Time("expires_at", session.ExpiresAt),
	)

	return &dto.SessionDetails{
		Session:      sessionResponse,
		RefreshToken: refreshToken,
	}, nil
}

// Helper methods
func cacheSession(session *models.Session) error {
	key := fmt.Sprintf("session:%s", session.Token)
	return redis.SetJSON(key, session, time.Until(session.ExpiresAt))
}

func getSessionFromCache(token string) (*models.Session, error) {
	key := fmt.Sprintf("session:%s", token)
	var session models.Session
	err := redis.GetJSON(key, &session)
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func getSession(tokenString string) (*models.Session, error) {
	// First check cache
	if session, err := getSessionFromCache(tokenString); err == nil {
		return session, nil
	}

	// Check database
	var session models.Session
	err := postgres.Client.Where("token = ? AND status = ? AND expires_at > ?",
		tokenString, constants.SessionStatusActive, time.Now()).
		First(&session).Error

	if err != nil {
		return nil, err
	}

	// Update last used
	now := time.Now()
	session.LastUsedAt = &now
	postgres.Client.Save(&session)

	// Cache the session
	cacheSession(&session)

	return &session, nil
}

func validateSession(token string, deviceInfo common.DeviceInfo) (*models.Session, error) {
	session, err := getSession(token)
	if err != nil {
		return nil, err
	}

	// Verify device fingerprint
	if session.DeviceID != deviceInfo.DeviceID {
		logger.Warn("Device mismatch detected",
			zap.String("expected_device", session.DeviceID),
			zap.String("actual_device", deviceInfo.DeviceID),
			zap.Uint("session_id", session.ID),
		)
		logSecurityEvent(session.UserID, constants.SecurityEventSuspiciousIP, "Device mismatch", &session.ID, deviceInfo)
		return nil, fmt.Errorf("invalid device")
	}

	// Check for suspicious IP
	if !isIPInHistory(session.ID, deviceInfo.ClientIP) {
		logSecurityEvent(session.UserID, constants.SecurityEventSuspiciousIP, "New IP address", &session.ID, deviceInfo)
	}

	// Update session activity without changing the token
	now := time.Now()
	if err := postgres.Client.Model(&session).Updates(map[string]interface{}{
		"last_active": now,
		"last_ips":    session.LastIPs,
	}).Error; err != nil {
		logger.Error("Failed to update session activity",
			zap.Error(err),
			zap.Uint("session_id", session.ID))
		return nil, fmt.Errorf("failed to update session: %w", err)
	}

	cacheSession(session)

	return session, nil
}

func isIPInHistory(sessionID uint, ip string) bool {
	var session models.Session
	err := postgres.Client.First(&session, sessionID).Error
	if err != nil {
		return false
	}

	for _, historicIP := range session.LastIPs {
		if historicIP == ip {
			return true
		}
	}
	return false
}

func logSecurityEvent(userID uint, eventType string, description string, sessionID *uint, deviceInfo common.DeviceInfo) error {
	event := &models.SecurityEvent{
		UserID:      userID,
		SessionID:   sessionID,
		EventType:   eventType,
		Description: description,
		DeviceInfo:  deviceInfo,
	}
	return postgres.Client.Create(event).Error
}

// verifyDeviceFingerprint validates device information against stored session data
func verifyDeviceFingerprint(session *models.Session, deviceInfo common.DeviceInfo) error {
	// Verify device ID match
	if session.DeviceInfo.DeviceID != deviceInfo.DeviceID {
		logger.Warn("Device ID mismatch",
			zap.String("session_device", session.DeviceInfo.DeviceID),
			zap.String("request_device", deviceInfo.DeviceID),
		)
		return fmt.Errorf("device fingerprint mismatch")
	}

	// Verify user agent match
	if session.DeviceInfo.UserAgent != deviceInfo.UserAgent {
		logger.Warn("User agent mismatch",
			zap.String("session_agent", session.DeviceInfo.UserAgent),
			zap.String("request_agent", deviceInfo.UserAgent),
		)
		return fmt.Errorf("user agent mismatch")
	}

	// Validate IP address
	if !isIPTrusted(session.ID, deviceInfo.ClientIP) {
		logger.Warn("Untrusted IP detected",
			zap.String("session_ip", session.DeviceInfo.ClientIP),
			zap.String("request_ip", deviceInfo.ClientIP),
		)
		return fmt.Errorf("untrusted IP address")
	}

	return nil
}

// isIPTrusted checks if the IP is in the trusted list or recent history
func isIPTrusted(sessionID uint, ip string) bool {
	var session models.Session
	if err := postgres.Client.First(&session, sessionID).Error; err != nil {
		return false
	}

	// Check if IP matches the original IP
	if session.DeviceInfo.ClientIP == ip {
		return true
	}

	// Check if IP is in recent history
	for _, historicIP := range session.DeviceInfo.LastIPs {
		if historicIP == ip {
			return true
		}
	}

	return false
}

// revokeSessionFamily invalidates all sessions and refresh tokens in a family
func revokeSessionFamily(tx *gorm.DB, familyID string) error {
	logger.Info("Revoking session family", zap.String("family_id", familyID))

	// Invalidate all sessions in the family
	if err := tx.Model(&models.Session{}).
		Where("family_id = ?", familyID).
		Updates(map[string]interface{}{
			"status":     constants.SessionStatusRevoked,
			"updated_at": time.Now(),
		}).Error; err != nil {
		return fmt.Errorf("failed to revoke sessions: %w", err)
	}

	// Invalidate all refresh tokens in the family
	if err := tx.Model(&models.RefreshToken{}).
		Where("family_id = ?", familyID).
		Updates(map[string]interface{}{
			"is_used":    true,
			"revoked_at": time.Now(),
		}).Error; err != nil {
		return fmt.Errorf("failed to revoke refresh tokens: %w", err)
	}

	// Clear cached sessions
	pattern := fmt.Sprintf("%s:family:%s:*", constants.RedisPrefixSession, familyID)
	keys, err := redis.Client.Keys(ctx, pattern).Result()
	if err != nil {
		logger.Error("Failed to get cached session keys", zap.Error(err))
		return err
	}

	for _, key := range keys {
		if err := redis.Client.Del(ctx, key).Err(); err != nil {
			logger.Error("Failed to delete cached session", zap.Error(err))
		}
	}

	return nil
}

// RefreshSession implements secure token refresh with device validation
func refreshSession(refreshToken string, deviceInfo common.DeviceInfo) (*dto.SessionDetails, error) {
	tx := postgres.Client.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Find and validate refresh token
	var token models.RefreshToken
	if err := tx.Where("token = ? AND is_used = ? AND revoked_at IS NULL",
		refreshToken, false).First(&token).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("invalid refresh token")
	}

	// Check token expiration
	if token.ExpiresAt.Before(time.Now()) {
		tx.Rollback()
		return nil, fmt.Errorf("refresh token expired")
	}

	// Get associated session
	var session models.Session
	if err := tx.First(&session, token.SessionID).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("session not found")
	}

	// Verify device fingerprint
	if err := verifyDeviceFingerprint(&session, deviceInfo); err != nil {
		// Log security event for fingerprint mismatch
		logSecurityEvent(session.UserID, constants.SecurityEventDeviceMismatch, err.Error(), &session.ID, deviceInfo)

		// Revoke entire session family on fingerprint mismatch
		if err := revokeSessionFamily(tx, session.FamilyID); err != nil {
			logger.Error("Failed to revoke session family", zap.Error(err))
		}

		tx.Rollback()
		return nil, fmt.Errorf("device verification failed")
	}

	// Mark current refresh token as used
	token.IsUsed = true
	now := time.Now()
	token.UsedAt = &now
	if err := tx.Save(&token).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to update refresh token")
	}

	// Generate new token pair
	newSessionToken := uuid.New().String()
	newRefreshToken := uuid.New().String()

	// Update session
	session.Token = newSessionToken
	session.ExpiresAt = time.Now().Add(constants.SessionDuration)
	session.LastUsedAt = &now
	session.DeviceInfo.LastActive = time.Now()

	// Update last IPs if current IP is new
	if session.DeviceInfo.ClientIP != deviceInfo.ClientIP {
		session.DeviceInfo.LastIPs = append(session.DeviceInfo.LastIPs, session.DeviceInfo.ClientIP)
		session.DeviceInfo.ClientIP = deviceInfo.ClientIP
	}

	if err := tx.Save(&session).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to update session")
	}

	// Create new refresh token
	newToken := &models.RefreshToken{
		UserID:    token.UserID,
		SessionID: session.ID,
		Token:     newRefreshToken,
		FamilyID:  session.FamilyID,
		ExpiresAt: time.Now().Add(constants.RefreshDuration),
	}

	if err := tx.Create(newToken).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to create new refresh token")
	}

	// Log successful refresh
	logSecurityEvent(session.UserID, constants.SecurityEventTokenRefresh, "Successfully refreshed session tokens", &session.ID, deviceInfo)

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction")
	}

	// Update session cache
	if err := cacheSession(&session); err != nil {
		logger.Error("Failed to cache refreshed session", zap.Error(err))
	}

	return &dto.SessionDetails{
		Session: &dto.SessionResponse{
			ID:         session.ID,
			Token:      session.Token,
			FamilyID:   session.FamilyID,
			ExpiresAt:  session.ExpiresAt,
			LastUsedAt: session.LastUsedAt,
			DeviceInfo: session.DeviceInfo,
		},
		RefreshToken: newRefreshToken,
	}, nil
}

// StartCleanupJobs initializes periodic cleanup tasks
func startCleanupJobs() {
	go cleanupExpiredSessions()
	go cleanupInvalidTokens()
}

func cleanupExpiredSessions() {
	ticker := time.NewTicker(6 * time.Hour)
	for range ticker.C {
		// Mark expired sessions
		result := postgres.Client.Exec(`
			UPDATE sessions 
			SET status = ? 
			WHERE status = ? 
			AND expires_at < ?`,
			constants.SessionStatusExpired,
			constants.SessionStatusActive,
			time.Now(),
		)

		if result.Error != nil {
			logger.Error("Failed to cleanup expired sessions", zap.Error(result.Error))
			continue
		}

		// Remove from cache
		if affected := result.RowsAffected; affected > 0 {
			logger.Info("Cleaned up expired sessions",
				zap.Int64("count", affected),
			)

			cleanupSessionCache()
		}
	}
}

func cleanupInvalidTokens() {
	ticker := time.NewTicker(12 * time.Hour)
	for range ticker.C {
		// Archive old refresh tokens
		result := postgres.Client.Exec(`
			UPDATE refresh_tokens
			SET used_at = ?
			WHERE used_at IS NULL
			AND expires_at < ?`,
			time.Now(),
			time.Now().Add(-24*time.Hour),
		)

		if result.Error != nil {
			logger.Error("Failed to cleanup invalid tokens", zap.Error(result.Error))
			continue
		}

		if affected := result.RowsAffected; affected > 0 {
			logger.Info("Cleaned up invalid tokens",
				zap.Int64("count", affected),
			)
		}
	}
}

func cleanupSessionCache() {
	pattern := "session:*"
	keys, err := redis.GetKeys(pattern)
	if err != nil {
		logger.Error("Failed to get session keys", zap.Error(err))
		return
	}

	for _, key := range keys {
		var session models.Session
		err := redis.GetJSON(key, &session)
		if err != nil {
			continue
		}

		if session.ExpiresAt.Before(time.Now()) ||
			session.Status == constants.SessionStatusExpired {
			redis.Delete(key)
		}
	}
}
