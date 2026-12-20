// Package settings holds Castrarium's app-wide settings - a singleton row
// an admin configures through Settings > General: a self-supplied TMDB
// API key (#185), the app name/URL fields, and a Castrarium API key for
// external tools (service-to-service auth, X-Api-Key header - see
// internal/api/middleware.go) from issue #27/#28's original scope. Locale
// and region fields from Seerr's own General settings aren't included yet
// - see the NOTICE.md entry for why.
package settings

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"

	"github.com/jackc/pgx/v5/pgxpool"
)

// General is the subset of app-wide settings exposed via
// GET/PUT /api/v1/settings/general.
type General struct {
	TMDBAPIKey string
	AppTitle   string
	AppURL     string
	APIKey     string
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// GetGeneral returns the current settings row.
func (r *Repository) GetGeneral(ctx context.Context) (*General, error) {
	var g General
	err := r.db.QueryRow(ctx, `SELECT tmdb_api_key, app_title, app_url, api_key FROM app_settings WHERE id = TRUE`).
		Scan(&g.TMDBAPIKey, &g.AppTitle, &g.AppURL, &g.APIKey)
	return &g, err
}

// UpdateGeneral applies a partial update: only non-nil fields are set, so
// independent Settings > General widgets (TMDB key, Application Title/URL)
// can each save their own field without blanking the others. The
// Castrarium API key isn't settable here - see RegenerateAPIKey.
func (r *Repository) UpdateGeneral(ctx context.Context, tmdbAPIKey, appTitle, appURL *string) error {
	if tmdbAPIKey != nil {
		if _, err := r.db.Exec(ctx, `UPDATE app_settings SET tmdb_api_key = $1 WHERE id = TRUE`, *tmdbAPIKey); err != nil {
			return err
		}
	}
	if appTitle != nil {
		if _, err := r.db.Exec(ctx, `UPDATE app_settings SET app_title = $1 WHERE id = TRUE`, *appTitle); err != nil {
			return err
		}
	}
	if appURL != nil {
		if _, err := r.db.Exec(ctx, `UPDATE app_settings SET app_url = $1 WHERE id = TRUE`, *appURL); err != nil {
			return err
		}
	}
	return nil
}

func newAPIKey() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// EnsureAPIKey generates and persists an API key if one isn't set yet,
// called once at startup so every instance has a key from the start,
// matching Seerr's behavior of always having one rather than requiring an
// explicit first generation.
func (r *Repository) EnsureAPIKey(ctx context.Context) error {
	var existing string
	if err := r.db.QueryRow(ctx, `SELECT api_key FROM app_settings WHERE id = TRUE`).Scan(&existing); err != nil {
		return err
	}
	if existing != "" {
		return nil
	}
	_, err := r.RegenerateAPIKey(ctx)
	return err
}

// RegenerateAPIKey issues and persists a new API key, invalidating the
// previous one, and returns it.
func (r *Repository) RegenerateAPIKey(ctx context.Context) (string, error) {
	key, err := newAPIKey()
	if err != nil {
		return "", err
	}
	if _, err := r.db.Exec(ctx, `UPDATE app_settings SET api_key = $1 WHERE id = TRUE`, key); err != nil {
		return "", err
	}
	return key, nil
}

// VerifyAPIKey reports whether key matches the current API key, using a
// constant-time comparison so response timing can't leak how much of the
// key a caller got right. Always false if no key is set (e.g. DB
// unavailable at startup).
func (r *Repository) VerifyAPIKey(ctx context.Context, key string) bool {
	if key == "" {
		return false
	}
	var current string
	if err := r.db.QueryRow(ctx, `SELECT api_key FROM app_settings WHERE id = TRUE`).Scan(&current); err != nil {
		return false
	}
	return current != "" && subtle.ConstantTimeCompare([]byte(current), []byte(key)) == 1
}
