package auth

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	resetPrefix   = "pwreset:"
	resetTokenTTL = 1 * time.Hour
)

// ResetStore holds short-lived password-reset tokens in Redis, the same
// opaque-token pattern as SessionStore above but with a short TTL and no
// cookie - the token travels in a URL instead.
type ResetStore struct {
	redis *redis.Client
}

func NewResetStore(rdb *redis.Client) *ResetStore {
	return &ResetStore{redis: rdb}
}

// Create issues a new reset token for userID.
func (s *ResetStore) Create(ctx context.Context, userID string) (string, error) {
	token, err := newToken()
	if err != nil {
		return "", err
	}

	if err := s.redis.Set(ctx, resetPrefix+token, userID, resetTokenTTL).Err(); err != nil {
		return "", err
	}
	return token, nil
}

// UserID returns the user ID a reset token was issued for, or an error if
// the token is unknown or expired.
func (s *ResetStore) UserID(ctx context.Context, token string) (string, error) {
	return s.redis.Get(ctx, resetPrefix+token).Result()
}

// Delete invalidates a reset token, e.g. once it's been used.
func (s *ResetStore) Delete(ctx context.Context, token string) error {
	return s.redis.Del(ctx, resetPrefix+token).Err()
}
