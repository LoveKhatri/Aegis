package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Rename to lowercase and make private
type limiter struct {
	client *redis.Client
	ctx    context.Context
	hooks  *hooks
}

func newLimiter(client *redis.Client) *limiter {
	return &limiter{
		client: client,
		ctx:    context.Background(),
		hooks:  &hooks{},
	}
}

// SetHooks allows setting event callbacks
func (l *limiter) setHooks(hooks *hooks) {
	l.hooks = hooks
}

// getData fetches all requests within the largest window
func (l *limiter) getData(key string, window time.Duration) ([]redis.Z, error) {
	now := time.Now()
	windowStart := now.Add(-window)
	zsetKey := fmt.Sprintf("ratelimit:%s", key)

	// Get all entries within window
	entries, err := l.client.ZRangeByScoreWithScores(l.ctx, zsetKey, &redis.ZRangeBy{
		Min: fmt.Sprintf("%d", windowStart.Unix()),
		Max: fmt.Sprintf("%d", now.Unix()),
	}).Result()

	return entries, err
}

// checkRule checks if requests within a specific rule's window would exceed its limit
func (l *limiter) checkRule(entries []redis.Z, rule rule) *Result {
	now := time.Now()
	windowStart := now.Add(-rule.Period)

	// Count requests within this rule's window
	var count int64
	for _, entry := range entries {
		if entry.Score >= float64(windowStart.Unix()) {
			count++
		}
	}

	remaining := rule.Limit - int(count) - 1 // -1 for potential new request
	return &Result{
		Allowed:      remaining >= 0,
		Remaining:    max(0, remaining),
		CurrentLimit: rule.Limit,
		ResetAfter:   rule.Period,
		CurrentCount: count,
	}
}

// updateData updates Redis with new request and cleanup
func (l *limiter) updateData(key string, window time.Duration) (*Result, error) {
	now := time.Now()
	windowStart := now.Add(-window)
	zsetKey := fmt.Sprintf("ratelimit:%s", key)

	pipe := l.client.TxPipeline()
	pipe.ZRemRangeByScore(l.ctx, zsetKey, "0", fmt.Sprintf("%d", windowStart.Unix()))
	pipe.ZAdd(l.ctx, zsetKey, redis.Z{
		Score:  float64(now.Unix()),
		Member: now.UnixNano(),
	})
	pipe.ZCard(l.ctx, zsetKey)
	pipe.Expire(l.ctx, zsetKey, window)

	results, err := pipe.Exec(l.ctx)
	if err != nil {
		return nil, err
	}

	currentCount := results[2].(*redis.IntCmd).Val()
	return &Result{
		Allowed:      true,
		Remaining:    0, // Will be updated by caller
		CurrentLimit: 0, // Will be updated by caller
		ResetAfter:   window,
		CurrentCount: currentCount,
	}, nil
}

// fastRateLimit provides an optimized path for single rule rate limiting
func (l *limiter) fastRateLimit(key string, rule rule) (*Result, error) {
	now := time.Now()
	windowStart := now.Add(-rule.Period)
	zsetKey := fmt.Sprintf("ratelimit:%s", key)

	// Single pipeline for cleanup, add, and count
	pipe := l.client.TxPipeline()
	pipe.ZRemRangeByScore(l.ctx, zsetKey, "0", fmt.Sprintf("%d", windowStart.Unix()))
	pipe.ZAdd(l.ctx, zsetKey, redis.Z{
		Score:  float64(now.Unix()),
		Member: now.UnixNano(),
	})
	pipe.ZCard(l.ctx, zsetKey)
	pipe.Expire(l.ctx, zsetKey, rule.Period)

	results, err := pipe.Exec(l.ctx)
	if err != nil {
		return nil, err
	}

	currentCount := results[2].(*redis.IntCmd).Val()
	remaining := rule.Limit - int(currentCount)
	allowed := remaining >= 0

	result := &Result{
		Allowed:      allowed,
		Remaining:    max(0, remaining),
		CurrentLimit: rule.Limit,
		ResetAfter:   rule.Period - now.Sub(windowStart),
		CurrentCount: currentCount,
	}

	// Trigger appropriate hooks
	if !allowed && l.hooks.OnLimitReached != nil {
		l.hooks.OnLimitReached(key, rule)
	}
	if allowed && l.hooks.OnAllowed != nil {
		l.hooks.OnAllowed(key, remaining)
	}

	return result, nil
}

// isRateLimited checks if request is allowed based on rules
func (l *limiter) isRateLimited(key string, rules []rule) (*Result, error) {
	// Fast path for single rule
	if len(rules) == 1 {
		return l.fastRateLimit(key, rules[0])
	}

	// Find largest window
	var maxWindow time.Duration
	for _, rule := range rules {
		if rule.Period > maxWindow {
			maxWindow = rule.Period
		}
	}

	// Get all data once
	entries, err := l.getData(key, maxWindow)
	if err != nil {
		return nil, err
	}

	// Check all rules against existing data
	var mostRestrictive *Result
	for _, rule := range rules {
		result := l.checkRule(entries, rule)
		if !result.Allowed {
			return result, nil
		}
		if mostRestrictive == nil || result.Remaining < mostRestrictive.Remaining {
			mostRestrictive = result
		}
	}

	// All rules passed, update data
	result, err := l.updateData(key, maxWindow)
	if err != nil {
		return nil, err
	}

	// Copy over the allowed state and limits
	result.Remaining = mostRestrictive.Remaining
	result.CurrentLimit = mostRestrictive.CurrentLimit

	return result, nil
}

// Block manually blocks a key for a specified duration.
// Unlike rate limiting, blocking is immediate and absolute.
// The block is implemented using a separate Redis key with TTL.
// key: Identifier to block (e.g., "api/users:ip:192.168.1.1")
// duration: How long the block should last
func (l *limiter) block(key string, duration time.Duration) error {
	blockKey := fmt.Sprintf("ratelimit:blocked:%s", key)
	err := l.client.Set(l.ctx, blockKey, true, duration).Err()

	if err == nil && l.hooks.OnBlocked != nil {
		l.hooks.OnBlocked(key, duration)
	}

	return err
}

// IsBlocked checks if a key is currently blocked and returns remaining block duration.
// Returns (blocked status, remaining duration)
// - If blocked: returns (true, remaining duration)
// - If not blocked: returns (false, 0)
// - TTL < 0 means key doesn't exist (-2) or has no expiry (-1)
func (l *limiter) isBlocked(key string) (bool, time.Duration) {
	blockKey := fmt.Sprintf("ratelimit:blocked:%s", key)
	ttl, err := l.client.TTL(l.ctx, blockKey).Result()
	if err != nil || ttl < 0 {
		return false, 0
	}
	return true, ttl
}

// checkWithoutIncrement checks if a request would be allowed without incrementing the counter
func (l *limiter) checkWithoutIncrement(key string, rule rule) (*Result, error) {
	now := time.Now()
	windowStart := now.Add(-rule.Period)
	zsetKey := fmt.Sprintf("ratelimit:%s", key)

	pipe := l.client.TxPipeline()
	pipe.ZRemRangeByScore(l.ctx, zsetKey, "0", fmt.Sprintf("%d", windowStart.Unix()))
	pipe.ZCard(l.ctx, zsetKey)

	results, err := pipe.Exec(l.ctx)
	if err != nil {
		return nil, err
	}

	currentCount := results[1].(*redis.IntCmd).Val()
	remaining := rule.Limit - int(currentCount) - 1

	return &Result{
		Allowed:      remaining >= 0,
		Remaining:    max(0, remaining),
		CurrentLimit: rule.Limit,
		ResetAfter:   rule.Period - now.Sub(windowStart),
	}, nil
}

func (l *limiter) increment(key string, rule rule) (*Result, error) {
	now := time.Now()
	windowStart := now.Add(-rule.Period)
	zsetKey := fmt.Sprintf("ratelimit:%s", key)

	pipe := l.client.TxPipeline()
	pipe.ZRemRangeByScore(l.ctx, zsetKey, "0", fmt.Sprintf("%d", windowStart.Unix()))
	pipe.ZAdd(l.ctx, zsetKey, redis.Z{
		Score:  float64(now.Unix()),
		Member: now.UnixNano(),
	})
	pipe.ZCard(l.ctx, zsetKey)
	pipe.Expire(l.ctx, zsetKey, rule.Period)

	results, err := pipe.Exec(l.ctx)
	if err != nil {
		return nil, err
	}

	currentCount := results[2].(*redis.IntCmd).Val()
	remaining := rule.Limit - int(currentCount)

	result := &Result{
		Allowed:      true,
		Remaining:    remaining,
		CurrentLimit: rule.Limit,
		ResetAfter:   rule.Period - now.Sub(windowStart),
	}

	if remaining == 0 && l.hooks.OnLimitReached != nil {
		l.hooks.OnLimitReached(key, rule)
	}
	if l.hooks.OnAllowed != nil {
		l.hooks.OnAllowed(key, remaining)
	}

	return result, nil
}
