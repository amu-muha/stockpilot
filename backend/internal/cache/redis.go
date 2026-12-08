package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Client wraps go-redis to provide graceful cache-aside operations and rate limiting.
type Client struct {
	rdb *redis.Client
}

// Connect initializes a Redis client and verifies connectivity.
func Connect(ctx context.Context, redisURL string) (*Client, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		// Fallback if host:port was provided without redis:// scheme.
		opts = &redis.Options{Addr: redisURL}
	}

	rdb := redis.NewClient(opts)
	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := rdb.Ping(pingCtx).Err(); err != nil {
		_ = rdb.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return &Client{rdb: rdb}, nil
}

// Close closes the underlying Redis connection.
func (c *Client) Close() error {
	if c == nil || c.rdb == nil {
		return nil
	}
	return c.rdb.Close()
}

// Ping checks Redis availability.
func (c *Client) Ping(ctx context.Context) error {
	if c == nil || c.rdb == nil {
		return fmt.Errorf("redis client not configured")
	}
	return c.rdb.Ping(ctx).Err()
}

// GetJSON retrieves a JSON-encoded value from Redis. Returns false on miss or error.
func (c *Client) GetJSON(ctx context.Context, key string, dst any) bool {
	if c == nil || c.rdb == nil {
		return false
	}
	val, err := c.rdb.Get(ctx, key).Bytes()
	if err != nil {
		return false
	}
	if err := json.Unmarshal(val, dst); err != nil {
		return false
	}
	return true
}

// SetJSON stores a JSON-encoded value in Redis with the given TTL. Errors are ignored so Redis outages degrade gracefully.
func (c *Client) SetJSON(ctx context.Context, key string, value any, ttl time.Duration) {
	if c == nil || c.rdb == nil {
		return
	}
	data, err := json.Marshal(value)
	if err != nil {
		return
	}
	_ = c.rdb.Set(ctx, key, data, ttl).Err()
}

// Delete removes one or more keys from Redis.
func (c *Client) Delete(ctx context.Context, keys ...string) {
	if c == nil || c.rdb == nil || len(keys) == 0 {
		return
	}
	_ = c.rdb.Del(ctx, keys...).Err()
}

// Generation returns the current integer generation for a versioned cache namespace (e.g. "products:list:gen").
func (c *Client) Generation(ctx context.Context, genKey string) int64 {
	if c == nil || c.rdb == nil {
		return 0
	}
	val, err := c.rdb.Get(ctx, genKey).Int64()
	if err != nil {
		return 0
	}
	return val
}

// BumpGeneration increments a versioned cache namespace key to invalidate all keys under it.
func (c *Client) BumpGeneration(ctx context.Context, genKey string) {
	if c == nil || c.rdb == nil {
		return
	}
	_ = c.rdb.Incr(ctx, genKey).Err()
}

// AllowRate checks and increments a fixed-window rate limit counter in Redis.
// Returns (allowed, remaining, resetAfter, err). If Redis is nil or unavailable, it fails open.
func (c *Client) AllowRate(ctx context.Context, key string, limit int, window time.Duration) (bool, int, time.Duration, error) {
	if c == nil || c.rdb == nil {
		return true, limit, window, nil
	}

	pipe := c.rdb.TxPipeline()
	incr := pipe.Incr(ctx, key)
	ttlCmd := pipe.TTL(ctx, key)
	if _, err := pipe.Exec(ctx); err != nil {
		return true, limit, window, err
	}

	count := int(incr.Val())
	ttl := ttlCmd.Val()
	if count == 1 || ttl < 0 {
		_ = c.rdb.Expire(ctx, key, window).Err()
		ttl = window
	}

	remaining := limit - count
	if remaining < 0 {
		remaining = 0
	}
	return count <= limit, remaining, ttl, nil
}
