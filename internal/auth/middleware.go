package auth

import (
	"net/http"
	"strings"
	"time"

	"github.com/LoveKhatri/aegis/types/common"
	"github.com/LoveKhatri/aegis/types/constants"
	"github.com/gin-gonic/gin"
)

// exemptPaths stores paths that don't require authentication
var exemptPaths []string = []string{
	"/auth/login",
	"/auth/signup",
}

// SetExemptPaths sets the paths that will be exempt from authentication
func SetExemptPaths(paths ...string) {
	exemptPaths = paths
}

// Middleware handles authentication and session validation
func Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip auth for exempt paths
		if isPathExempt(c.Request.URL.Path) {
			c.Next()
			return
		}

		deviceInfo := common.DeviceInfo{
			UserAgent:      c.Request.UserAgent(),
			ClientIP:       c.ClientIP(),
			DeviceID:       c.GetHeader("X-Device-ID"),
			AcceptLanguage: c.GetHeader("Accept-Language"),
			LastActive:     time.Now(),
		}

		// Get auth token from cookie
		authCookie, err := c.Cookie("_auth")
		if err != nil {
			// Try to refresh using refresh token
			if refreshed, err := handleTokenRefresh(c, deviceInfo); err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": "unauthorized",
					"code":  "AUTH_REQUIRED",
				})
				c.Abort()

				return
			} else if refreshed {
				c.Next()
				return
			}
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
				"code":  "AUTH_REQUIRED",
			})
			c.Abort()
			return
		}

		// Validate session
		session, err := validateSession(authCookie, deviceInfo)
		if err != nil {
			if err.Error() == "session expired" {
				if refreshed, err := handleTokenRefresh(c, deviceInfo); err != nil {
					c.JSON(http.StatusUnauthorized, gin.H{
						"error": "unauthorized",
						"code":  "SESSION_EXPIRED",
					})
					c.Abort()
					return
				} else if refreshed {
					c.Next()
					return
				}
			}

			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
				"code":  "INVALID_SESSION",
			})
			c.Abort()
			return
		}

		c.Set("session", session)
		c.Set("user_id", session.UserID)
		c.Next()
	}
}

// handleTokenRefresh attempts to refresh the session using refresh token
func handleTokenRefresh(c *gin.Context, deviceInfo common.DeviceInfo) (bool, error) {
	refreshCookie, err := c.Cookie("_refresh")
	if err != nil {
		return false, err
	}

	sessionDetails, err := refreshSession(refreshCookie, deviceInfo)
	if err != nil {
		return false, err
	}

	SetSecureCookie(c, "_auth", sessionDetails.Session.Token, int(constants.SessionDuration.Seconds()))
	SetSecureCookie(c, "_refresh", sessionDetails.RefreshToken, int(constants.RefreshDuration.Seconds()))

	c.Set("session", sessionDetails.Session)
	c.Set("user_id", sessionDetails.Session.ID)

	return true, nil
}

// isPathExempt checks if the current path is exempt from authentication
func isPathExempt(path string) bool {
	for _, exemptPath := range exemptPaths {
		if strings.HasPrefix(path, exemptPath) {
			return true
		}
	}
	return false
}
