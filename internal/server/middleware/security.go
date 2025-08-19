// Package middleware provides HTTP middleware components for security, logging, and request handling.
package middleware

import (
	"net/http"

	"slices"

	"github.com/gin-gonic/gin"
)

// Security-related configurations
var (
	// defaultSecurityHeaders defines security headers that protect against common web vulnerabilities:
	// - HSTS: Forces HTTPS usage and prevents downgrade attacks
	// - X-Content-Type-Options: Prevents MIME-type sniffing
	// - X-Frame-Options: Prevents clickjacking attacks
	// - X-XSS-Protection: Enables browser's XSS filtering
	// - Referrer-Policy: Controls how much referrer information is included
	// - CSP: Restricts resource loading to same origin
	defaultSecurityHeaders = map[string]string{
		"Strict-Transport-Security": "max-age=31536000; includeSubDomains",
		"X-Content-Type-Options":    "nosniff",
		"X-Frame-Options":           "DENY",
		"X-XSS-Protection":          "1; mode=block",
		"Referrer-Policy":           "strict-origin-when-cross-origin",
		"Content-Security-Policy":   "default-src 'self'",
	}
	// corsConfig defines Cross-Origin Resource Sharing (CORS) settings
	// that control how the API can be accessed from different origins.
	// The current configuration allows:
	// - Specific origin for the frontend application
	// - Common HTTP methods for REST APIs
	// - Essential headers for auth and CSRF protection
	// - Credentials for authenticated requests
	corsConfig = struct {
		AllowOrigins     []string
		AllowMethods     string
		AllowHeaders     string
		ExposeHeaders    string
		AllowCredentials bool
	}{
		// Using the development frontend origin instead of wildcard
		// For production, you should use configuration to set this dynamically
		AllowOrigins:     []string{"http://localhost:3000", "http://192.168.1.13:3000"},
		AllowMethods:     "GET, POST, PUT, PATCH, DELETE, OPTIONS",
		AllowHeaders:     "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, X-Request-ID",
		ExposeHeaders:    "Content-Length, Access-Control-Allow-Origin, Access-Control-Allow-Headers, Cache-Control, Content-Language, Content-Type",
		AllowCredentials: true,
	}
)

// SecurityHeaders middleware applies pre-computed security headers
func securityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		for key, value := range defaultSecurityHeaders {
			c.Header(key, value)
		}
		c.Next()
	}
}

// CORS handles CORS headers and preflight requests
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		// For security, only set the specific allowed origin if it matches our config
		// This prevents arbitrary origins from being allowed
		allowed := slices.Contains(corsConfig.AllowOrigins, origin)
		if allowed {
			c.Header("Access-Control-Allow-Origin", origin)
		} else if origin != "" {
			// For development convenience, log when origins don't match
			// In production, you might want to log this as a warning
			c.Writer.Header().Set("X-CORS-Status", "Origin not allowed: "+origin)
		}

		c.Header("Access-Control-Allow-Methods", corsConfig.AllowMethods)
		c.Header("Access-Control-Allow-Headers", corsConfig.AllowHeaders)
		c.Header("Access-Control-Expose-Headers", corsConfig.ExposeHeaders)

		if corsConfig.AllowCredentials {
			c.Header("Access-Control-Allow-Credentials", "true")
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
