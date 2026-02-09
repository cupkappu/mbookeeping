package security

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RateLimiter implements token bucket rate limiting using Redis
type RateLimiter struct {
	redis     *redis.Client
	limit     int
	window    time.Duration
	keyPrefix string
}

// RateLimitConfig holds rate limiter configuration
type RateLimitConfig struct {
	Redis     *redis.Client
	Limit     int
	Window    time.Duration
	KeyPrefix string
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(config RateLimitConfig) *RateLimiter {
	if config.KeyPrefix == "" {
		config.KeyPrefix = "rate_limit"
	}
	if config.Limit == 0 {
		config.Limit = 100
	}
	if config.Window == 0 {
		config.Window = time.Minute
	}

	return &RateLimiter{
		redis:     config.Redis,
		limit:     config.Limit,
		window:    config.Window,
		keyPrefix: config.KeyPrefix,
	}
}

// Allow checks if a request is allowed under the rate limit
func (r *RateLimiter) Allow(ctx context.Context, key string) (bool, error) {
	fullKey := fmt.Sprintf("%s:%s", r.keyPrefix, key)

	// Use Redis Lua script for atomic operation
	script := `
		local key = KEYS[1]
		local limit = tonumber(ARGV[1])
		local window = tonumber(ARGV[2])
		
		local current = redis.call("GET", key)
		if current == false then
			redis.call("SET", key, 1, "EX", window)
			return 1
		end
		
		current = tonumber(current)
		if current < limit then
			redis.call("INCR", key)
			return 1
		end
		
		return 0
	`

	result, err := r.redis.Eval(ctx, script, []string{fullKey}, r.limit, int(r.window.Seconds())).Result()
	if err != nil {
		return false, fmt.Errorf("rate limit check failed: %w", err)
	}

	allowed, ok := result.(int64)
	if !ok {
		return false, fmt.Errorf("unexpected result type from rate limit script")
	}

	return allowed == 1, nil
}

// GetRemaining returns remaining requests in current window
func (r *RateLimiter) GetRemaining(ctx context.Context, key string) (int, error) {
	fullKey := fmt.Sprintf("%s:%s", r.keyPrefix, key)

	val, err := r.redis.Get(ctx, fullKey).Int()
	if err == redis.Nil {
		return r.limit, nil
	}
	if err != nil {
		return 0, err
	}

	remaining := r.limit - val
	if remaining < 0 {
		remaining = 0
	}
	return remaining, nil
}
