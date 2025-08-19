package ratelimit

// import (
// 	"fmt"
// 	"net/http"

// 	"github.com/gin-gonic/gin"
// )

// // Middleware integrates rate limiting with the Gin framework.
// // It handles both IP-based and user-based rate limiting strategies.
// type Middleware struct {
// 	manager *Manager
// }

// // NewMiddleware creates a new rate limiting middleware instance
// func NewMiddleware(manager *Manager) *Middleware {
// 	return &Middleware{manager: manager}
// }

// // Handle returns a Gin middleware function that enforces rate limits.
// // For each request, it:
// // 1. Determines the request path
// // 2. Loads applicable rate limit rules
// // 3. Checks for existing blocks
// // 4. Enforces rate limits
// // 5. Sets standard rate limit headers (X-RateLimit-*)
// func (m *Middleware) Handle() gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		// Get route path, fallback to raw URL path if route not matched
// 		path := c.FullPath()
// 		if path == "" {
// 			path = c.Request.URL.Path
// 		}

// 		// Skip if no rules defined for this path
// 		rules := m.manager.GetRules(path)
// 		if len(rules) == 0 {
// 			c.Next()
// 			return
// 		}

// 		// Check each rule
// 		for _, rule := range rules {
// 			// Determine identifier based on strategy (IP or User)
// 			identifier := c.ClientIP() // Default to IP-based
// 			if rule.Strategy == StrategyUser {
// 				if userID, exists := c.Get("user_id"); exists {
// 					identifier = userID.(string)
// 				}
// 			}

// 			key := m.manager.buildKey(path, identifier, rule.Strategy)

// 			// Check for manual blocks first
// 			if blocked, remaining := m.manager.limiter.IsBlocked(key); blocked {
// 				// Set reset header and return 429 status
// 				c.Header("X-RateLimit-Reset", remaining.String())
// 				c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
// 					"code":  "118",
// 					"error": "Rate limit exceeded",
// 				})
// 				return
// 			}

// 			result, err := m.manager.limiter.Allow(key, rule)
// 			if err != nil {
// 				c.Next() // Continue on errors to avoid blocking requests
// 				return
// 			}

// 			// Set standard rate limit headers
// 			c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", result.CurrentLimit))
// 			c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", result.Remaining))
// 			c.Header("X-RateLimit-Reset", result.ResetAfter.String())

// 			// Return 429 if limit exceeded
// 			if !result.Allowed {
// 				c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
// 					"code":  "119",
// 					"error": "Rate limit exceeded",
// 				})
// 				return
// 			}
// 		}

// 		c.Next()
// 	}
// }
