// Package middleware provides HTTP middleware components for security, logging, and request handling.
package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/LoveKhatri/aegis/internal/auth"
	"github.com/LoveKhatri/aegis/pkg/logger"
	"github.com/LoveKhatri/aegis/pkg/ratelimit"
	"github.com/LoveKhatri/aegis/pkg/utils"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// Setup configures the middleware stack for the Gin router in the correct order
// to ensure proper request processing. The order is important as each middleware
// may depend on context set by previous middleware.
//
// Middleware order:
// 1. Common middleware (logging, request ID, recovery)
// 2. Security middleware (headers, CORS, CSRF)
//
// Parameters:
// - router: The Gin router instance to configure
// - cache: Redis client for distributed state (required for security middleware)
//
// Returns an error if security middleware initialization fails
func Setup(router *gin.Engine, cache *redis.Client) error {
	// Common middleware first (logging, request ID, etc)
	router.Use(
		requestLogger(),                 // Request logging (first for complete request logging)
		requestID(),                     // Request ID generation/propagation
		ratelimit.RateLimitMiddleware(), // Rate limiting (early to prevent excess resource usage)
		gin.Recovery(),                  // Panic recovery (always last as safety net)
		securityHeaders(),               // Security headers (early to set secure defaults)
		corsMiddleware(),                // CORS (before CSRF to allow preflight requests)
		csrfMiddleware(),                // CSRF protection (before auth to prevent unauthorized requests)
		auth.Middleware(),               // Authentication (after CSRF to protect authenticated routes)
	)

	return nil
}

// RequestLogger creates a middleware that logs HTTP request details using structured logging.
// It captures:
// - Request path and method
// - Query parameters
// - Client IP
// - Response status
// - Request duration
// - Request ID (if present)
// - User ID (if authenticated)
//
// Special handling:
// - Skips logging for health check endpoints
// - Warns about slow requests (>1s)
// - Logs errors with appropriate severity
func requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		// Add request ID to context if present
		if rid := c.GetHeader("X-Request-ID"); rid != "" {
			c.Set("request_id", rid)
		}

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		logFields := []zap.Field{
			zap.String("path", path),
			zap.String("method", c.Request.Method),
			zap.Int("status", status),
			zap.Duration("latency", latency),
			// zap.String("ip", c.ClientIP()),
		}

		if query != "" {
			logFields = append(logFields, zap.String("query", query))
		}

		if rid, exists := c.Get("request_id"); exists {
			logFields = append(logFields, zap.String("request_id", rid.(string)))
		}

		if userID, exists := c.Get("user_id"); exists {
			logFields = append(logFields, zap.Any("user_id", userID))
		}

		if latency > time.Second {
			logger.Warn("Slow request", logFields...)
		} else if status >= 500 {
			logger.Error("Server error", logFields...)
		} else if status >= 400 {
			logger.Warn("Client error", logFields...)
		} else {
			logger.Info("Request processed", logFields...)
		}
	}
}

// RequestID middleware ensures each request has a unique identifier for tracing.
// If X-Request-ID header is present, it's propagated; otherwise, a new ID is generated.
// The ID is a 32-character hex string (16 bytes) from a cryptographically secure source.
// Falls back to timestamp-based ID if random generation fails.
func requestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := c.GetHeader("X-Request-ID")
		if rid == "" {
			rid = utils.GenerateRequestID()
		}
		c.Request.Header.Set("X-Request-ID", rid)
		c.Header("X-Request-ID", rid)
		c.Next()
	}
}

// Validate creates a type-safe validation middleware for the given model type T.
// It performs two levels of validation:
// 1. JSON binding validation (syntax, types)
// 2. Struct tag validation (business rules)
//
// The validated model is stored in context as "validatedBody" for handlers to use.
// Validation errors are returned in a standardized format with field-level details.
func Validate[T any]() gin.HandlerFunc {
	return func(c *gin.Context) {
		var model T
		if err := c.ShouldBindJSON(&model); err != nil {
			if validationErrors, ok := err.(validator.ValidationErrors); ok {
				// Collect all validation errors
				fields := make([]string, 0, len(validationErrors))
				for _, verr := range validationErrors {
					fields = append(fields, strings.ToLower(verr.Field()))
				}

				c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
					"code":   "VALIDATION_ERROR",
					"error":  fmt.Sprintf("validation failed for: %s", strings.Join(fields, ", ")),
					"fields": fields,
				})
				return
			}

			// For JSON parsing errors
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"code":  "INVALID_JSON",
				"error": "Invalid JSON format",
				"field": "body",
			})
			return
		}

		c.Set("validatedBody", model)
		c.Next()
	}
}
