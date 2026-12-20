// Package settings holds Castrarium's app-wide settings - a singleton row
// an admin configures through Settings > General: a self-supplied TMDB
// API key (#185), and the app name/URL fields from issue #27/#28's
// original scope. Locale and region fields from Seerr's own General
// settings aren't included yet - see the NOTICE.md entry for why.
package settings

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// General is the subset of app-wide settings exposed via
// GET/PUT /api/v1/settings/general.
type General struct {
	TMDBAPIKey string
	AppTitle   string
	AppURL     string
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
	err := r.db.QueryRow(ctx, `SELECT tmdb_api_key, app_title, app_url FROM app_settings WHERE id = TRUE`).
		Scan(&g.TMDBAPIKey, &g.AppTitle, &g.AppURL)
	return &g, err
}

// UpdateGeneral applies a partial update: only non-nil fields are set, so
// independent Settings > General widgets (TMDB key, Application Title/URL)
// can each save their own field without blanking the others.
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
