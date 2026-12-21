-- Sonarr-style General settings (host, proxy, logging), edited in the app
-- and applied at the next start (#280).
ALTER TABLE app_settings ADD COLUMN IF NOT EXISTS host_config JSONB NOT NULL DEFAULT '{}'::jsonb;
