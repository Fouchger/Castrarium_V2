package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Migrate applies Castrarium's schema. Statements are idempotent
// (CREATE ... IF NOT EXISTS) rather than versioned migrations, since the
// schema is still small and changing fast during Phase 2 - a real
// migration tool can replace this once it's worth the overhead.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	const schema = `
CREATE TABLE IF NOT EXISTS users (
	id TEXT PRIMARY KEY,
	email TEXT NOT NULL UNIQUE,
	display_name TEXT NOT NULL DEFAULT '',
	password_hash TEXT,
	plex_id TEXT UNIQUE,
	plex_username TEXT,
	plex_token TEXT,
	avatar TEXT,
	is_admin BOOLEAN NOT NULL DEFAULT FALSE,
	permissions BIGINT NOT NULL DEFAULT 0,
	is_owner BOOLEAN NOT NULL DEFAULT FALSE,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE users ADD COLUMN IF NOT EXISTS permissions BIGINT NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN IF NOT EXISTS is_owner BOOLEAN NOT NULL DEFAULT FALSE;

-- Singleton row (id is always TRUE) holding app-wide settings an admin
-- configures through Settings > General, e.g. a self-supplied TMDB API
-- key instead of the TMDB_API_KEY env var - see internal/settings.
CREATE TABLE IF NOT EXISTS app_settings (
	id BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (id),
	tmdb_api_key TEXT NOT NULL DEFAULT '',
	app_title TEXT NOT NULL DEFAULT 'Castrarium',
	app_url TEXT NOT NULL DEFAULT '',
	api_key TEXT NOT NULL DEFAULT ''
);
INSERT INTO app_settings (id) VALUES (TRUE) ON CONFLICT (id) DO NOTHING;

ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS app_title TEXT NOT NULL DEFAULT 'Castrarium';
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS app_url TEXT NOT NULL DEFAULT '';
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS api_key TEXT NOT NULL DEFAULT '';
`
	if _, err := pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("applying schema: %w", err)
	}

	return nil
}
