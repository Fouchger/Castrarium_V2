package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RateLimiter is a small fixed-window counter in Redis, shared across API
// replicas. It fails open (allows the request) if Redis is unreachable so
// an outage can't lock everyone out; Redis being down already fails
// sessions anyway.
type RateLimiter struct {
	redis *redis.Client
}

func NewRateLimiter(rdb *redis.Client) *RateLimiter {
	return &RateLimiter{redis: rdb}
}

// Hit records one attempt for key within the window and reports whether the
// caller is still within limit, plus how long until the window resets.
func (l *RateLimiter) Hit(ctx context.Context, key string, limit int, window time.Duration) (allowed bool, retryAfter time.Duration) {
	k := "ratelimit:" + key
	pipe := l.redis.TxPipeline()
	incr := pipe.Incr(ctx, k)
	pipe.ExpireNX(ctx, k, window)
	ttl := pipe.TTL(ctx, k)
	if _, err := pipe.Exec(ctx); err != nil {
		return true, 0
	}
	if incr.Val() > int64(limit) {
		return false, ttl.Val()
	}
	return true, 0
}

// Blocked reports whether key has already reached limit, without counting
// a new attempt. Used for account lockout checks before verifying a
// password.
func (l *RateLimiter) Blocked(ctx context.Context, key string, limit int) (bool, time.Duration) {
	k := "ratelimit:" + key
	n, err := l.redis.Get(ctx, k).Int64()
	if err != nil || n < int64(limit) {
		return false, 0
	}
	return true, l.redis.TTL(ctx, k).Val()
}

// Reset clears key (e.g. a successful login clears the account's failures).
func (l *RateLimiter) Reset(ctx context.Context, key string) {
	_ = l.redis.Del(ctx, "ratelimit:"+key).Err()
}

// Key builds a namespaced limiter key.
func Key(scope, id string) string { return fmt.Sprintf("%s:%s", scope, id) }
