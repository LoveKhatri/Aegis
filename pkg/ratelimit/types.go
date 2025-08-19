package ratelimit

import "time"

// Strategy defines the rate limiting scope
type Strategy string

const (
	// StrategyIP limits requests based on client IP address
	StrategyIP Strategy = "ip"
	// StrategyUser limits requests based on authenticated user ID
	StrategyUser Strategy = "user"
	// StrategyGlobal applies limits across all requests for a path
	StrategyGlobal Strategy = "global"
)

// RuleOptions provides a public configuration interface for rate limiting rules.
// This is the primary way to configure rate limits for routes.
type RuleOptions struct {
	// Limit defines maximum number of requests allowed
	Limit int
	// Period defines the time window for the limit (e.g., 100 requests per hour)
	Period time.Duration
	// Strategy determines how requests are grouped (by IP, user, or globally)
	Strategy Strategy
	// Preset allows using predefined rule sets from configuration
	Preset string
}

// Result represents the outcome of a rate limit check.
// It provides detailed information about the request status
// and remaining limits.
type Result struct {
	// Allowed indicates if the request can proceed
	Allowed bool
	// Remaining shows how many requests are left in the current window
	Remaining int
	// ResetAfter indicates when the current window expires
	ResetAfter time.Duration
	// RetryAfter suggests when to retry if request was blocked
	RetryAfter *time.Duration
	// CurrentLimit shows the total limit being enforced
	CurrentLimit int
	// CurrentCount represents total requests in current window
	CurrentCount int64
}

// Private types used internally by the package

// rule represents an internal rate limit configuration
type rule struct {
	Limit    int
	Period   time.Duration
	Strategy Strategy
}

// ruleSet groups rules for a specific path and handles preset management
type ruleSet struct {
	Name   string
	Rules  []rule
	Preset string
}

// hooks defines callback functions for monitoring rate limit events
type hooks struct {
	// OnLimitReached is called when a request hits the rate limit
	OnLimitReached func(key string, rule rule)
	// OnBlocked is called when a request is blocked
	OnBlocked func(key string, duration time.Duration)
	// OnAllowed is called when a request is allowed
	OnAllowed func(key string, remaining int)
}
