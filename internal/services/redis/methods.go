package redis

import (
	"encoding/json"
	"fmt"
	"time"
)

const (
	SessionPrefix = "session:"
)

// SetJSON stores a value in Redis as JSON with expiration
func SetJSON(key string, value interface{}, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}
	return Client.Set(ctx, key, data, expiration).Err()
}

// GetJSON retrieves a JSON value from Redis and unmarshals it into the destination
func GetJSON(key string, dest interface{}) error {
	data, err := Client.Get(ctx, key).Bytes()
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

// SetString stores a string value in Redis with expiration
func SetString(key string, value string, expiration time.Duration) error {
	return Client.Set(ctx, key, value, expiration).Err()
}

// GetString retrieves a string value from Redis
func GetString(key string) (string, error) {
	return Client.Get(ctx, key).Result()
}

// SetInt stores an integer value in Redis with expiration
func SetInt(key string, value int64, expiration time.Duration) error {
	return Client.Set(ctx, key, value, expiration).Err()
}

// GetInt retrieves an integer value from Redis
func GetInt(key string) (int64, error) {
	return Client.Get(ctx, key).Int64()
}

// Delete removes a key from Redis
func Delete(key string) error {
	return Client.Del(ctx, key).Err()
}

// DeleteByPattern deletes all keys matching the given pattern
func DeleteByPattern(pattern string) error {
	keys, err := Client.Keys(ctx, pattern).Result()
	if err != nil {
		return err
	}

	if len(keys) > 0 {
		return Client.Del(ctx, keys...).Err()
	}
	return nil
}

// Exists checks if a key exists in Redis
func Exists(key string) (bool, error) {
	result, err := Client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return result > 0, nil
}

// Increment increments a counter with optional expiration reset
func Increment(key string, expiration time.Duration) (int64, error) {
	pipe := Client.Pipeline()
	incr := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, expiration)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return 0, err
	}

	return incr.Val(), nil
}

// Decrement decrements a counter with optional expiration reset
func Decrement(key string, expiration time.Duration) (int64, error) {
	pipe := Client.Pipeline()
	decr := pipe.Decr(ctx, key)
	pipe.Expire(ctx, key, expiration)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return 0, err
	}

	return decr.Val(), nil
}

// SetWithTTL sets a value with a TTL, returning true if the key was set
func SetWithTTL(key string, value interface{}, ttl time.Duration) (bool, error) {
	return Client.SetNX(ctx, key, value, ttl).Result()
}

// GetTTL gets the remaining TTL of a key
func GetTTL(key string) (time.Duration, error) {
	return Client.TTL(ctx, key).Result()
}

// ExtendTTL extends the TTL of a key
func ExtendTTL(key string, duration time.Duration) error {
	return Client.Expire(ctx, key, duration).Err()
}

// GetKeys returns all keys matching the pattern
func GetKeys(pattern string) ([]string, error) {
	return Client.Keys(ctx, pattern).Result()
}

// IncrementCounter increments a counter with optional expiration reset
func IncrementCounter(key string, expiration time.Duration) (int64, error) {
	return Increment(key, expiration)
}

// IsRateLimited checks if a key has exceeded rate limit
func IsRateLimited(key string, limit int64) (bool, error) {
	count, err := Client.Get(ctx, key).Int64()
	if err != nil {
		return false, err
	}
	return count > limit, nil
}
