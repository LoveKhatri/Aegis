// Package ratelimit provides a distributed rate limiting system.
// It supports multiple strategies (IP, user, global), configurable
// time windows, and preset configurations.
package ratelimit

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/LoveKhatri/aegis/config"
	"github.com/LoveKhatri/aegis/internal/services/redis"
	"github.com/LoveKhatri/aegis/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var (
	instance *limiter
	m        *manager
	once     sync.Once
)

// Initialize sets up the rate limiter with Redis backend and monitoring.
// It should be called before using any rate limiting functions.
// Thread-safe: Uses sync.Once to ensure single initialization.
func Initialize() {
	once.Do(func() {
		instance = newLimiter(redis.Client)

		// Set up monitoring hooks
		instance.setHooks(&hooks{
			OnLimitReached: func(key string, rule rule) {
				logger.Warn("Rate limit reached",
					zap.String("key", key),
					zap.Int("limit", rule.Limit),
					zap.Duration("period", rule.Period),
				)
			},
			OnBlocked: func(key string, duration time.Duration) {
				logger.Warn("IP blocked",
					zap.String("key", key),
					zap.Duration("duration", duration),
				)
			},
		})

		m = newManager(instance, config.Config.RateLimit)
	})
}

// CheckLimit verifies if a request should be allowed based on configured rules.
// It checks for blocks first, then applies rate limiting rules.
// Returns a Result containing limit status and remaining requests.
// Thread-safe: Safe for concurrent use.
func CheckLimit(path, identifier string) (*Result, error) {
	if m == nil {
		Initialize()
	}

	rules := m.getRules(path)
	if len(rules) == 0 {
		return &Result{
			Allowed:      true,
			Remaining:    -1, // -1 indicates no limit
			CurrentLimit: -1,
			ResetAfter:   0,
		}, nil
	}

	// Check if blocked first
	key := m.buildKey(path, identifier, StrategyIP)
	if blocked, remaining := instance.isBlocked(key); blocked {
		return &Result{
			Allowed:      false,
			Remaining:    0,
			ResetAfter:   remaining,
			RetryAfter:   &remaining,
			CurrentLimit: 0,
		}, nil
	}

	// Check all rules at once
	return instance.isRateLimited(key, rules)
}

// AddRule configures rate limiting rules for a specific path.
// It supports both single and multiple rules, with optional presets.
// Thread-safe: Safe for concurrent use.
func AddRule(path string, opts ...RuleOptions) error {
	if m == nil {
		Initialize()
	}

	rs := &ruleSet{
		Name: path,
	}

	// Optimize for single rule case
	if len(opts) == 1 {
		if opts[0].Preset != "" {
			rs.Preset = opts[0].Preset
		} else {
			rs.Rules = []rule{{
				Limit:    opts[0].Limit,
				Period:   opts[0].Period,
				Strategy: opts[0].Strategy,
			}}
		}
	} else {
		// Multiple rules case
		// Convert all options to rules
		rules := make([]rule, len(opts))
		for i, opt := range opts {
			rules[i] = rule{
				Limit:    opt.Limit,
				Period:   opt.Period,
				Strategy: opt.Strategy,
			}
		}
		rs.Rules = rules
	}

	m.addRule(path, rs)
	return nil
}

// Block manually blocks an identifier for a specified duration.
// This is separate from rate limiting and provides absolute blocking.
func Block(path, identifier string, duration time.Duration) error {
	if m == nil {
		Initialize()
	}

	key := m.buildKey(path, identifier, StrategyIP)
	return instance.block(key, duration)
}

// RateLimitMiddleware returns a Gin middleware that enforces rate limits.
// It automatically extracts client IP or user ID based on the strategy.
// Headers are set to help clients track their rate limit status.
func RateLimitMiddleware() gin.HandlerFunc {
	if m == nil {
		Initialize()
	}

	return func(c *gin.Context) {
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}

		rules := m.getRules(path)
		if len(rules) == 0 {
			c.Next()
			return
		}

		// Get identifier based on first rule's strategy
		identifier := c.ClientIP()
		if rules[0].Strategy == StrategyUser {
			if userID, exists := c.Get("user_id"); exists {
				identifier = userID.(string)
			}
		}

		key := m.buildKey(path, identifier, rules[0].Strategy)

		// Check if blocked
		if blocked, remaining := instance.isBlocked(key); blocked {
			c.Header("X-RateLimit-Reset", remaining.String())
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded",
				"code":  "RATELIMIT_BLOCKED",
			})
			return
		}

		// Check all rules at once
		result, err := instance.isRateLimited(key, rules)
		if err != nil {
			logger.Error("Rate limit check failed", zap.Error(err))
			c.Next() // Continue on errors
			return
		}

		// Set rate limit headers
		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", result.CurrentLimit))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", result.Remaining))
		c.Header("X-RateLimit-Reset", result.ResetAfter.String())

		if !result.Allowed {
			// if result.RetryAfter != nil {
			// 	c.Header("Retry-After", fmt.Sprintf("%.0f", result.RetryAfter.Seconds()))
			// }
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded",
				"code":  "RATELIMIT_EXCEEDED",
			})
			return
		}

		c.Next()
	}
}
