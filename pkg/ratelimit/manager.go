package ratelimit

import (
	"fmt"
	"sync"
	"time"

	"github.com/LoveKhatri/aegis/config"
)

// manager handles rate limit rules and their application.
// It supports both preset rules from config and custom rules per path.
// Thread-safe operations are ensured using RWMutex.
type manager struct {
	limiter *limiter
	rules   map[string]*ruleSet
	presets map[string][]rule
	mu      sync.RWMutex
}

// newManager creates a manager instance and processes config presets.
// It converts duration strings from config (e.g., "1m", "1h") into time.Duration
// and initializes rules with the default strategy.
func newManager(limiter *limiter, cfg config.RateLimitConfig) *manager {
	m := &manager{
		limiter: limiter,
		rules:   make(map[string]*ruleSet),
		presets: make(map[string][]rule),
	}

	// Convert config presets to rules
	for name, preset := range cfg.Presets {
		rules := make([]rule, len(preset))
		for i, p := range preset {
			duration, _ := time.ParseDuration(p.Period)
			rules[i] = rule{
				Limit:    p.Limit,
				Period:   duration,
				Strategy: Strategy(cfg.DefaultStrategy),
			}
		}
		m.presets[name] = rules
	}

	return m
}

// addRule associates rate limit rules with a specific path.
// If a preset name is provided (e.g., "low", "medium", "high"),
// it will use the preset rules instead of custom rules.
// Thread-safe: Uses exclusive lock as it modifies the rules map.
func (m *manager) addRule(path string, rules *ruleSet) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if rules.Preset != "" {
		if preset, ok := m.presets[rules.Preset]; ok {
			rules.Rules = preset
		}
	}
	m.rules[path] = rules
}

// getRules retrieves rate limit rules for a specific path.
// If no rules are defined for the path, returns the "low" preset rules.
// Thread-safe: Uses read lock as it only reads from the maps.
func (m *manager) getRules(path string) []rule {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if ruleSet, ok := m.rules[path]; ok {
		return ruleSet.Rules
	}
	// Return default rules from low preset
	return m.presets["low"]
}

// buildKey generates a Redis key based on path, identifier and strategy.
// Key format varies by strategy:
// - IP: "path:ip:192.168.1.1"
// - User: "path:user:user_123"
// - Global: "path:global:all"
// Falls back to IP strategy if unknown strategy provided.
func (m *manager) buildKey(path, identifier string, strategy Strategy) string {
	switch strategy {
	case StrategyIP:
		return fmt.Sprintf("%s:ip:%s", path, identifier)
	case StrategyUser:
		return fmt.Sprintf("%s:user:%s", path, identifier)
	case StrategyGlobal:
		return fmt.Sprintf("%s:global:%s", path, identifier)
	default:
		return fmt.Sprintf("%s:ip:%s", path, identifier)
	}
}
