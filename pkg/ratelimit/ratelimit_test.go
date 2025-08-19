package ratelimit

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/LoveKhatri/aegis/config"
	"github.com/LoveKhatri/aegis/pkg/testutils"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/suite"
)

type RateLimitTestSuite struct {
	suite.Suite
	ctx         context.Context
	redis       *testutils.TestContainer
	redisClient *redis.Client
}

func TestRateLimit(t *testing.T) {
	suite.Run(t, new(RateLimitTestSuite))
}

func (s *RateLimitTestSuite) SetupSuite() {
	s.ctx = context.Background()

	// Start Redis container
	redisContainer, err := testutils.StartRedisContainer(s.ctx)
	s.Require().NoError(err)
	s.redis = redisContainer

	// Create Redis client
	s.redisClient = redis.NewClient(&redis.Options{
		Addr: s.redis.URI,
		DB:   0,
	})

	// Verify connection
	s.Require().NoError(s.redisClient.Ping(s.ctx).Err())
}

func (s *RateLimitTestSuite) TearDownSuite() {
	s.redisClient.Close()
	s.redis.Container.Terminate(s.ctx)
}

func (s *RateLimitTestSuite) SetupTest() {
	// Clear Redis before each test
	s.redisClient.FlushDB(s.ctx)

	// Re-initialize limiter and manager for each test
	instance = newLimiter(s.redisClient)
	m = newManager(instance, config.RateLimitConfig{
		DefaultStrategy: "ip",
		Presets: map[string][]config.RateLimitPreset{
			"low": {
				{Limit: 2, Period: "1s"},
			},
		},
	})
}

// Test cases organized by functionality
func (s *RateLimitTestSuite) TestBasicRateLimiting() {
	// Remove initialization from here since it's in SetupTest
	s.Run("Single Rule Test", func() {
		AddRule("/test", RuleOptions{
			Limit:    3,
			Period:   time.Second,
			Strategy: StrategyIP,
		})

		// First 3 requests should pass
		for i := 0; i < 3; i++ {
			result, err := CheckLimit("/test", "127.0.0.1")
			s.Require().NoError(err)
			s.True(result.Allowed)
			s.Equal(3-i-1, result.Remaining)
		}

		// 4th request should fail
		result, err := CheckLimit("/test", "127.0.0.1")
		s.Require().NoError(err)
		s.False(result.Allowed)
		s.Equal(0, result.Remaining)
	})
}

func (s *RateLimitTestSuite) TestMultipleRules() {
	s.Run("Multiple Rules Test", func() {
		AddRule("/login",
			RuleOptions{
				Limit:    2,
				Period:   5 * time.Second,
				Strategy: StrategyIP,
			},
			RuleOptions{
				Limit:    5,
				Period:   time.Minute,
				Strategy: StrategyIP,
			},
		)

		// Test both limits
		for i := 0; i < 2; i++ {
			result, err := CheckLimit("/login", "127.0.0.1")
			fmt.Printf("\n\nRequest %d: %+v\n\n", i, result)
			s.Require().NoError(err)
			s.True(result.Allowed)
			s.Equal(2-i-1, result.Remaining)
		}

		// Should hit the per-second limit first
		result, err := CheckLimit("/login", "127.0.0.1")
		fmt.Printf("\n\nFinal request: %+v\n\n", result)
		s.Require().NoError(err)
		s.False(result.Allowed)
		s.Equal(0, result.Remaining)
	})
}

func (s *RateLimitTestSuite) TestBlocking() {
	s.Run("Manual Blocking Test", func() {
		// Block an IP
		err := Block("/api", "127.0.0.1", time.Minute)
		s.Require().NoError(err)

		// Check if blocked
		result, err := CheckLimit("/api", "127.0.0.1")
		s.Require().NoError(err)
		s.False(result.Allowed)
		s.NotNil(result.RetryAfter)
	})
}

func (s *RateLimitTestSuite) TestPresets() {
	s.Run("Preset Rules Test", func() {
		AddRule("/public", RuleOptions{
			Preset: "low",
		})

		// Test preset limits
		for i := 0; i < 2; i++ {
			result, err := CheckLimit("/public", "127.0.0.1")
			s.Require().NoError(err)
			s.True(result.Allowed)
		}

		result, err := CheckLimit("/public", "127.0.0.1")
		s.Require().NoError(err)
		s.False(result.Allowed)
	})
}
