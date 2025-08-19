package utils

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

// generateRequestID creates a unique request identifier using cryptographically
// secure random bytes. The ID is 32 characters long (16 bytes encoded as hex).
// Falls back to timestamp-based ID if random generation fails.
func GenerateRequestID() string {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return time.Now().Format("20060102150405.000000")
	}
	return hex.EncodeToString(b)
}
