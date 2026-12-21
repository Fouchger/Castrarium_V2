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

-- At most one instance owner, even under concurrent first-user bootstraps
-- (#255). Skipped (with a notice) on databases that already hold several
-- owners from before this guard existed, so startup never fails on them.
DO $$
BEGIN
	CREATE UNIQUE INDEX IF NOT EXISTS users_single_owner ON users (is_owner) WHERE is_owner;
EXCEPTION WHEN unique_violation THEN
	RAISE NOTICE 'users_single_owner not created: multiple owners already exist';
END
$$;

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

-- Settings > Media Servers (issue #29/#30): which media server type is
-- configured, its connection details, and its library list. Jellyfin/Emby
-- fields are stored even though there's no real client talking to them
-- yet (internal/api/mediaservers.go), so nothing is lost once one exists.
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS media_server_type TEXT NOT NULL DEFAULT '';
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS plex_ip TEXT NOT NULL DEFAULT '';
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS plex_port INTEGER NOT NULL DEFAULT 32400;
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS plex_use_ssl BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS plex_machine_id TEXT NOT NULL DEFAULT '';
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS plex_server_name TEXT NOT NULL DEFAULT '';
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS plex_libraries JSONB NOT NULL DEFAULT '[]';
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS jellyfin_url TEXT NOT NULL DEFAULT '';
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS jellyfin_api_key TEXT NOT NULL DEFAULT '';
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS jellyfin_server_name TEXT NOT NULL DEFAULT '';
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS jellyfin_libraries JSONB NOT NULL DEFAULT '[]';
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS plex_web_app_url TEXT NOT NULL DEFAULT '';

-- Tautulli (optional, Plex-only, configured alongside Plex on Seerr's own
-- Plex settings page): watch-history stats for Plex media. Persistence
-- only, same as Seerr's own save action - no live connection test.
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS tautulli_hostname TEXT NOT NULL DEFAULT '';
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS tautulli_port INTEGER NOT NULL DEFAULT 8181;
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS tautulli_use_ssl BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS tautulli_url_base TEXT NOT NULL DEFAULT '';
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS tautulli_api_key TEXT NOT NULL DEFAULT '';
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS tautulli_external_url TEXT NOT NULL DEFAULT '';

-- Settings > Notifications (issue #31/#32): one JSON object per
-- notification agent (email/webpush/discord/gotify/ntfy/pushbullet/
-- pushover/slack/telegram/webhook), keyed by agent id, each an arbitrary
-- object holding that agent's own fields - see internal/settings
-- (GetNotificationAgent/SetNotificationAgent) rather than one column per
-- agent per field, since the shape differs per agent and there are 10 of
-- them.
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS notification_agents JSONB NOT NULL DEFAULT '{}'::jsonb;
`
	if _, err := pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("applying schema: %w", err)
	}

	return nil
}
