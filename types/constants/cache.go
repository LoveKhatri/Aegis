package constants

import "time"

// RateLimitKey represents different types of rate limiting
type RateLimitKey string

const (
	RateLimitLogin    RateLimitKey = "login"
	RateLimitRefresh  RateLimitKey = "refresh"
	RateLimitEndpoint RateLimitKey = "endpoint"
)

// Cache key prefixes
const (
	RedisPrefixSession       = "session:"
	RedisPrefixRateLimit     = "ratelimit:"
	RedisPrefixBlock         = "block:"
	RedisPrefixToken         = "token:"
	RedisPrefixLoginAttempts = "login_attempts:"
	RedisPrefixIPHistory     = "ip_history:"
	RedisPrefixCSRF          = "csrf:"
	RedisPrefixUserSessions  = "user_sessions:"
)

// TTL constants
const (
	RedisSessionTTL      = time.Hour
	RedisRateLimitTTL    = time.Hour * 24
	RedisBlockTTL        = time.Hour * 24
	RedisTempBlockTTL    = time.Minute * 15
	CSRFTokenDuration    = time.Hour
	LoginAttemptsTimeout = time.Minute * 15
	IPHistoryTimeout     = time.Hour * 24
)
