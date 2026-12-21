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
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	CookieName    = "castrarium_session"
	sessionPrefix = "session:"
	// userSessionsPrefix indexes each user's live session tokens
	// (a Redis set) so they can all be revoked on password change/reset,
	// user deletion, a permission change, or "sign out everywhere".
	userSessionsPrefix = "usersessions:"
	sessionTTL         = 30 * 24 * time.Hour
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

// IsSecureRequest reports whether the client connection is HTTPS, either
// directly or as reported by a TLS-terminating reverse proxy.
func IsSecureRequest(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	return strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

func sessionCookie(r *http.Request, value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     CookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   IsSecureRequest(r),
		SameSite: http.SameSiteLaxMode,
	}
}

// Create issues a new session for userID and sets its cookie on w. The
// cookie is marked Secure whenever the request arrived over HTTPS (directly
// or via X-Forwarded-Proto from a TLS-terminating proxy).
func (s *SessionStore) Create(ctx context.Context, w http.ResponseWriter, r *http.Request, userID string) error {
	token, err := newToken()
	if err != nil {
		return err
	}

	pipe := s.redis.TxPipeline()
	pipe.Set(ctx, sessionPrefix+token, userID, sessionTTL)
	pipe.SAdd(ctx, userSessionsPrefix+userID, token)
	pipe.Expire(ctx, userSessionsPrefix+userID, sessionTTL)
	if _, err := pipe.Exec(ctx); err != nil {
		return err
	}

	http.SetCookie(w, sessionCookie(r, token, int(sessionTTL.Seconds())))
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
		ctx := r.Context()
		if userID, err := s.redis.Get(ctx, sessionPrefix+cookie.Value).Result(); err == nil {
			_ = s.redis.SRem(ctx, userSessionsPrefix+userID, cookie.Value).Err()
		}
		_ = s.redis.Del(ctx, sessionPrefix+cookie.Value).Err()
	}

	http.SetCookie(w, sessionCookie(r, "", -1))
}

// RevokeUser deletes every session belonging to userID, except the one
// named by keep's cookie (pass nil to revoke all of them, including the
// caller's own). Used on password change/reset, user deletion, permission
// changes and "sign out everywhere".
func (s *SessionStore) RevokeUser(ctx context.Context, userID string, keep *http.Request) error {
	keepToken := ""
	if keep != nil {
		if c, err := keep.Cookie(CookieName); err == nil {
			keepToken = c.Value
		}
	}

	key := userSessionsPrefix + userID
	tokens, err := s.redis.SMembers(ctx, key).Result()
	if err != nil {
		return err
	}

	pipe := s.redis.TxPipeline()
	for _, t := range tokens {
		if t == keepToken {
			continue
		}
		pipe.Del(ctx, sessionPrefix+t)
		pipe.SRem(ctx, key, t)
	}
	_, err = pipe.Exec(ctx)
	return err
}
