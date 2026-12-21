-- Settings > Users (#270): default permissions for new users and the
-- sign-in policy toggles, plus global default request quotas (#273).
-- 32 is Seerr's default (REQUEST).
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS default_permissions BIGINT NOT NULL DEFAULT 32;
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS local_login BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS new_plex_login BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS new_jellyfin_login BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS movie_quota_limit INTEGER NOT NULL DEFAULT 0;
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS movie_quota_days INTEGER NOT NULL DEFAULT 7;
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS tv_quota_limit INTEGER NOT NULL DEFAULT 0;
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS tv_quota_days INTEGER NOT NULL DEFAULT 7;

-- Per-user quota overrides (#273). NULL means "use the global default".
-- Enforcement arrives with Requests (Phase 3); the model and UI land now.
ALTER TABLE users ADD COLUMN IF NOT EXISTS movie_quota_limit INTEGER;
ALTER TABLE users ADD COLUMN IF NOT EXISTS movie_quota_days INTEGER;
ALTER TABLE users ADD COLUMN IF NOT EXISTS tv_quota_limit INTEGER;
ALTER TABLE users ADD COLUMN IF NOT EXISTS tv_quota_days INTEGER;

-- Jellyfin/Emby identity (#272).
ALTER TABLE users ADD COLUMN IF NOT EXISTS jellyfin_user_id TEXT UNIQUE;
ALTER TABLE users ADD COLUMN IF NOT EXISTS jellyfin_username TEXT;
