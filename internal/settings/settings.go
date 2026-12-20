// Package settings holds Castrarium's app-wide settings - a singleton row
// an admin configures through Settings > General, starting with a
// self-supplied TMDB API key (issue #27/#28's General settings
// persistence, scoped for now to just this field).
package settings

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// General is the subset of app-wide settings exposed via
// GET/PUT /api/v1/settings/general.
type General struct {
	TMDBAPIKey string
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
	err := r.db.QueryRow(ctx, `SELECT tmdb_api_key FROM app_settings WHERE id = TRUE`).Scan(&g.TMDBAPIKey)
	return &g, err
}

// UpdateGeneral persists tmdbAPIKey.
func (r *Repository) UpdateGeneral(ctx context.Context, tmdbAPIKey string) error {
	_, err := r.db.Exec(ctx, `UPDATE app_settings SET tmdb_api_key = $1 WHERE id = TRUE`, tmdbAPIKey)
	return err
}
