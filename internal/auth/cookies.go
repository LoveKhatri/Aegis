package auth

import (
	"net/http"

	"github.com/LoveKhatri/aegis/config"
	"github.com/gin-gonic/gin"
)

// SetSecureCookie sets a cookie with secure defaults
func SetSecureCookie(c *gin.Context, name, value string, maxAge int) {
	secure := true
	httpOnly := true

	// For development, turn off Secure flag to allow HTTP
	if config.Config.App.Environment == "development" {
		secure = false
		// Note: Usually you want to keep httpOnly as true even in development
		// for better security, unless you specifically need JS access
		httpOnly = false
	}

	c.SetCookie(name, value, maxAge,
		"/",                      // Path
		config.Config.App.Domain, // Domain from config
		secure,                   // Secure - only HTTPS
		httpOnly,                 // HttpOnly - no JS access
	)

	// For local development, you might want to use SameSite=Lax instead of Strict
	var sameSite http.SameSite
	if config.Config.App.Environment == "development" {
		sameSite = http.SameSiteLaxMode
	} else {
		sameSite = http.SameSiteStrictMode
	}
	c.SetSameSite(sameSite)
}
