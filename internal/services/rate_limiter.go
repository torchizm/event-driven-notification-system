package services

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// RateLimiter implements token bucket rate limiting using Redis
type RateLimiter struct {
	redis *redis.Client
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(redis *redis.Client) *RateLimiter {
	return &RateLimiter{
		redis: redis,
	}
}

// Allow checks if a request is allowed based on the rate limit
// Uses token bucket algorithm: refills tokens per second up to max capacity
func (r *RateLimiter) Allow(ctx context.Context, channelID uuid.UUID, maxPerSecond int) (bool, error) {
	if maxPerSecond <= 0 {
		// No rate limit configured
		return true, nil
	}

	key := fmt.Sprintf("rate_limit:channel:%s", channelID.String())
	now := time.Now().Unix()

	// Lua script for atomic token bucket rate limiting
	// This ensures consistency even with multiple consumers
	script := `
		local key = KEYS[1]
		local max_tokens = tonumber(ARGV[1])
		local refill_rate = tonumber(ARGV[2])
		local now = tonumber(ARGV[3])

		local token_data = redis.call('HMGET', key, 'tokens', 'last_refill')
		local tokens = tonumber(token_data[1])
		local last_refill = tonumber(token_data[2])

		-- Initialize if not exists
		if tokens == nil then
			tokens = max_tokens
			last_refill = now
		end

		-- Calculate tokens to add based on time elapsed
		local time_elapsed = now - last_refill
		if time_elapsed > 0 then
			local tokens_to_add = time_elapsed * refill_rate
			tokens = math.min(max_tokens, tokens + tokens_to_add)
			last_refill = now
		end

		-- Try to consume 1 token
		if tokens >= 1 then
			tokens = tokens - 1
			redis.call('HMSET', key, 'tokens', tokens, 'last_refill', last_refill)
			redis.call('EXPIRE', key, 60)  -- Expire after 1 minute of inactivity
			return {1, tokens}  -- Allowed, return remaining tokens
		else
			redis.call('HMSET', key, 'tokens', tokens, 'last_refill', last_refill)
			redis.call('EXPIRE', key, 60)
			return {0, tokens}  -- Not allowed, return current tokens
		end
	`

	result, err := r.redis.Eval(ctx, script, []string{key}, maxPerSecond, maxPerSecond, now).Result()
	if err != nil {
		return false, fmt.Errorf("rate limiter error: %w", err)
	}

	// Parse result
	resultSlice, ok := result.([]interface{})
	if !ok || len(resultSlice) < 2 {
		return false, fmt.Errorf("unexpected rate limiter response")
	}

	allowedVal, ok := resultSlice[0].(int64)
	if !ok {
		return false, fmt.Errorf("invalid allowed value type")
	}
	allowed := allowedVal == 1
	return allowed, nil
}

// GetRemaining returns the number of remaining tokens for a channel
func (r *RateLimiter) GetRemaining(ctx context.Context, channelID uuid.UUID, maxPerSecond int) (int, error) {
	if maxPerSecond <= 0 {
		return maxPerSecond, nil
	}

	key := fmt.Sprintf("rate_limit:channel:%s", channelID.String())
	now := time.Now().Unix()

	tokenData, err := r.redis.HMGet(ctx, key, "tokens", "last_refill").Result()
	if err != nil {
		return 0, err
	}

	// Not initialized yet
	if tokenData[0] == nil {
		return maxPerSecond, nil
	}

	tokens, err := strconv.ParseFloat(tokenData[0].(string), 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse tokens: %w", err)
	}

	lastRefill, err := strconv.ParseInt(tokenData[1].(string), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse last_refill: %w", err)
	}

	// Calculate refilled tokens
	timeElapsed := now - lastRefill
	if timeElapsed > 0 {
		tokensToAdd := float64(timeElapsed * int64(maxPerSecond))
		tokens = minFloat64(float64(maxPerSecond), tokens+tokensToAdd)
	}

	return int(tokens), nil
}

// Reset clears the rate limit state for a channel
func (r *RateLimiter) Reset(ctx context.Context, channelID uuid.UUID) error {
	key := fmt.Sprintf("rate_limit:channel:%s", channelID.String())
	return r.redis.Del(ctx, key).Err()
}

func minFloat64(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
