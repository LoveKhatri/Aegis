package middleware

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"

	"github.com/LoveKhatri/aegis/config"
	"github.com/gin-gonic/gin"
)

const (
	csrfCookieName = "csrf-token"
	csrfHeaderName = "X-CSRF-Token"
)

var (
	// csrfExemptPaths defines endpoints that don't require CSRF protection:
	csrfExemptPaths = map[string]bool{
		"/health":      true,
		"/metrics":     true,
		"/api/webhook": true,
		// TODO: remove them from exempt paths in future
		"/auth/login":  true,
		"/auth/signup": true,
	}

	csrfSecret = config.Config.Security.CSRFSecret
)

// generateCSRFToken creates a new token and its hash
func generateCSRFToken() (string, string, error) {
	// Generate random token
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", "", err
	}
	token := base64.URLEncoding.EncodeToString(tokenBytes)

	// Create hash using HMAC-SHA256
	h := hmac.New(sha256.New, []byte(csrfSecret))
	h.Write([]byte(token))
	hash := base64.URLEncoding.EncodeToString(h.Sum(nil))

	return token, hash, nil
}

// validateCSRFToken validates the token from header against cookie
func validateCSRFToken(token, cookieValue string) bool {
	// Split cookie value into token and hash
	parts := strings.Split(cookieValue, "|")
	if len(parts) != 2 {
		return false
	}
	cookieToken, storedHash := parts[0], parts[1]

	// Verify tokens match
	if token != cookieToken {
		return false
	}

	// Verify hash
	h := hmac.New(sha256.New, []byte(csrfSecret))
	h.Write([]byte(token))
	computedHash := base64.URLEncoding.EncodeToString(h.Sum(nil))

	return computedHash == storedHash
}

// CSRFMiddleware handles CSRF protection using double submit cookie pattern
func csrfMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip for exempt paths
		if csrfExemptPaths[c.Request.URL.Path] {
			c.Next()
			return
		}

		// Set new CSRF token for all responses
		token, hash, err := generateCSRFToken()
		if err == nil {
			c.SetCookie(
				csrfCookieName,
				fmt.Sprintf("%s|%s", token, hash),
				3600,  // 1 hour
				"/",   // Path
				"",    // Domain
				true,  // Secure
				false, // Not HTTP only - JavaScript needs access
			)
		}

		// Only validate for state-changing methods
		if c.Request.Method != "GET" && c.Request.Method != "HEAD" && c.Request.Method != "OPTIONS" {
			cookieToken, err := c.Cookie(csrfCookieName)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"error": "Missing CSRF cookie",
				})
				return
			}

			headerToken := c.GetHeader(csrfHeaderName)
			if headerToken == "" {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"error": "Missing CSRF token in headers",
				})
				return
			}

			if !validateCSRFToken(headerToken, cookieToken) {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"error": "Invalid CSRF token",
				})
				return
			}
		}

		c.Next()
	}
}
