// Package auth handles session issuance (an opaque token in an HttpOnly
// cookie, looked up in Redis - simpler than Seerr's server-side session
// store, but the same idea: the cookie carries no meaning by itself) and
// Plex.tv OAuth. Local password hashing lives here too.
package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	CookieName    = "castrarium_session"
	sessionPrefix = "session:"
	sessionTTL    = 30 * 24 * time.Hour
)

type SessionStore struct {
	redis *redis.Client
}

func NewSessionStore(rdb *redis.Client) *SessionStore {
	return &SessionStore{redis: rdb}
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Create issues a new session for userID and sets its cookie on w.
func (s *SessionStore) Create(ctx context.Context, w http.ResponseWriter, userID string) error {
	token, err := newToken()
	if err != nil {
		return err
	}

	if err := s.redis.Set(ctx, sessionPrefix+token, userID, sessionTTL).Err(); err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(sessionTTL.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

// UserID returns the session's user ID, or "" if r carries no valid
// session cookie.
func (s *SessionStore) UserID(r *http.Request) string {
	cookie, err := r.Cookie(CookieName)
	if err != nil {
		return ""
	}

	userID, err := s.redis.Get(r.Context(), sessionPrefix+cookie.Value).Result()
	if err != nil {
		return ""
	}
	return userID
}

// Destroy clears the session named by r's cookie, if any, and expires the
// cookie on w.
func (s *SessionStore) Destroy(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(CookieName); err == nil {
		_ = s.redis.Del(r.Context(), sessionPrefix+cookie.Value).Err()
	}

	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}
