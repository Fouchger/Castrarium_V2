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
	"encoding/json"
	"fmt"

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

// MediaServerLibrary is one library section on a configured media server
// (issue #29/#30): its Plex/Jellyfin library key, display name, content
// type, and whether Castrarium should use it. Shared by the Plex and
// Jellyfin/Emby library lists - both are stored/shaped the same way even
// though only Plex's is ever populated by a real sync today.
type MediaServerLibrary struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Enabled bool   `json:"enabled"`
}

// MediaServers is the Settings > Media Servers configuration (issue
// #29/#30): which server type is active, Plex's connection details and
// discovered libraries (both real), and Jellyfin/Emby's connection
// details and libraries (persisted, but not yet backed by a real client -
// see internal/api/mediaservers.go and the NOTICE.md entry for why).
type MediaServers struct {
	Type string

	PlexIP         string
	PlexPort       int
	PlexUseSSL     bool
	PlexWebAppURL  string
	PlexMachineID  string
	PlexServerName string
	PlexLibraries  []MediaServerLibrary

	JellyfinURL        string
	JellyfinAPIKey     string
	JellyfinServerName string
	JellyfinLibraries  []MediaServerLibrary

	TautulliHostname    string
	TautulliPort        int
	TautulliUseSSL      bool
	TautulliURLBase     string
	TautulliAPIKey      string
	TautulliExternalURL string
}

func unmarshalLibraries(raw []byte) ([]MediaServerLibrary, error) {
	var libs []MediaServerLibrary
	if len(raw) == 0 {
		return libs, nil
	}
	if err := json.Unmarshal(raw, &libs); err != nil {
		return nil, fmt.Errorf("decoding libraries: %w", err)
	}
	return libs, nil
}

// GetMediaServers returns the current Settings > Media Servers row.
func (r *Repository) GetMediaServers(ctx context.Context) (*MediaServers, error) {
	var m MediaServers
	var plexLibs, jellyfinLibs []byte
	err := r.db.QueryRow(ctx, `
		SELECT media_server_type, plex_ip, plex_port, plex_use_ssl, plex_web_app_url, plex_machine_id, plex_server_name, plex_libraries,
		       jellyfin_url, jellyfin_api_key, jellyfin_server_name, jellyfin_libraries,
		       tautulli_hostname, tautulli_port, tautulli_use_ssl, tautulli_url_base, tautulli_api_key, tautulli_external_url
		FROM app_settings WHERE id = TRUE`).
		Scan(&m.Type, &m.PlexIP, &m.PlexPort, &m.PlexUseSSL, &m.PlexWebAppURL, &m.PlexMachineID, &m.PlexServerName, &plexLibs,
			&m.JellyfinURL, &m.JellyfinAPIKey, &m.JellyfinServerName, &jellyfinLibs,
			&m.TautulliHostname, &m.TautulliPort, &m.TautulliUseSSL, &m.TautulliURLBase, &m.TautulliAPIKey, &m.TautulliExternalURL)
	if err != nil {
		return nil, err
	}

	if m.PlexLibraries, err = unmarshalLibraries(plexLibs); err != nil {
		return nil, err
	}
	if m.JellyfinLibraries, err = unmarshalLibraries(jellyfinLibs); err != nil {
		return nil, err
	}
	return &m, nil
}

// MediaServersUpdate is a partial update for UpdateMediaServers: only
// non-nil fields are set, same partial-update discipline as UpdateGeneral,
// so the server-type selector, the Plex connect action, and the
// Jellyfin/Emby save action never blank each other's fields.
type MediaServersUpdate struct {
	Type           *string
	PlexIP         *string
	PlexPort       *int
	PlexUseSSL     *bool
	PlexWebAppURL  *string
	JellyfinURL    *string
	JellyfinAPIKey *string
}

func (r *Repository) UpdateMediaServers(ctx context.Context, u MediaServersUpdate) error {
	fields := []struct {
		column string
		value  any
	}{
		{"media_server_type", u.Type},
		{"plex_ip", u.PlexIP},
		{"plex_port", u.PlexPort},
		{"plex_use_ssl", u.PlexUseSSL},
		{"plex_web_app_url", u.PlexWebAppURL},
		{"jellyfin_url", u.JellyfinURL},
		{"jellyfin_api_key", u.JellyfinAPIKey},
	}
	for _, f := range fields {
		switch v := f.value.(type) {
		case *string:
			if v == nil {
				continue
			}
			if _, err := r.db.Exec(ctx, `UPDATE app_settings SET `+f.column+` = $1 WHERE id = TRUE`, *v); err != nil {
				return err
			}
		case *int:
			if v == nil {
				continue
			}
			if _, err := r.db.Exec(ctx, `UPDATE app_settings SET `+f.column+` = $1 WHERE id = TRUE`, *v); err != nil {
				return err
			}
		case *bool:
			if v == nil {
				continue
			}
			if _, err := r.db.Exec(ctx, `UPDATE app_settings SET `+f.column+` = $1 WHERE id = TRUE`, *v); err != nil {
				return err
			}
		}
	}
	return nil
}

// TautulliUpdate is a partial update for UpdateTautulli, same discipline as
// MediaServersUpdate. Tautulli (issue #29/#30) is persistence-only, same
// as Seerr's own Tautulli save action - no live connection test.
type TautulliUpdate struct {
	Hostname    *string
	Port        *int
	UseSSL      *bool
	URLBase     *string
	APIKey      *string
	ExternalURL *string
}

func (r *Repository) UpdateTautulli(ctx context.Context, u TautulliUpdate) error {
	fields := []struct {
		column string
		value  any
	}{
		{"tautulli_hostname", u.Hostname},
		{"tautulli_port", u.Port},
		{"tautulli_use_ssl", u.UseSSL},
		{"tautulli_url_base", u.URLBase},
		{"tautulli_api_key", u.APIKey},
		{"tautulli_external_url", u.ExternalURL},
	}
	for _, f := range fields {
		switch v := f.value.(type) {
		case *string:
			if v == nil {
				continue
			}
			if _, err := r.db.Exec(ctx, `UPDATE app_settings SET `+f.column+` = $1 WHERE id = TRUE`, *v); err != nil {
				return err
			}
		case *int:
			if v == nil {
				continue
			}
			if _, err := r.db.Exec(ctx, `UPDATE app_settings SET `+f.column+` = $1 WHERE id = TRUE`, *v); err != nil {
				return err
			}
		case *bool:
			if v == nil {
				continue
			}
			if _, err := r.db.Exec(ctx, `UPDATE app_settings SET `+f.column+` = $1 WHERE id = TRUE`, *v); err != nil {
				return err
			}
		}
	}
	return nil
}

// SetPlexConnection persists a successful Plex connection's identity,
// called after UpdateMediaServers saves the ip/port/useSsl fields and the
// handler confirms the server is reachable.
func (r *Repository) SetPlexConnection(ctx context.Context, machineID, serverName string) error {
	_, err := r.db.Exec(ctx, `UPDATE app_settings SET plex_machine_id = $1, plex_server_name = $2 WHERE id = TRUE`, machineID, serverName)
	return err
}

// SetPlexLibraries overwrites the stored Plex library list, e.g. after a
// sync fetches the server's current libraries.
func (r *Repository) SetPlexLibraries(ctx context.Context, libs []MediaServerLibrary) error {
	raw, err := json.Marshal(libs)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(ctx, `UPDATE app_settings SET plex_libraries = $1 WHERE id = TRUE`, raw)
	return err
}

// UpdatePlexLibraryEnabled toggles one library's enabled flag by id,
// reporting ok=false if no library with that id is stored.
func (r *Repository) UpdatePlexLibraryEnabled(ctx context.Context, libraryID string, enabled bool) (ok bool, err error) {
	m, err := r.GetMediaServers(ctx)
	if err != nil {
		return false, err
	}

	found := false
	for i := range m.PlexLibraries {
		if m.PlexLibraries[i].ID == libraryID {
			m.PlexLibraries[i].Enabled = enabled
			found = true
			break
		}
	}
	if !found {
		return false, nil
	}

	if err := r.SetPlexLibraries(ctx, m.PlexLibraries); err != nil {
		return false, err
	}
	return true, nil
}

// GetNotificationAgents returns every Settings > Notifications agent's
// stored config (issue #31/#32), keyed by agent id - an agent never saved
// simply isn't a key in the map, so callers (handleNotificationAgentsGet)
// can substitute an empty object themselves.
func (r *Repository) GetNotificationAgents(ctx context.Context) (map[string]json.RawMessage, error) {
	var raw []byte
	if err := r.db.QueryRow(ctx, `SELECT notification_agents FROM app_settings WHERE id = TRUE`).Scan(&raw); err != nil {
		return nil, err
	}
	agents := map[string]json.RawMessage{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &agents); err != nil {
			return nil, fmt.Errorf("decoding notification agents: %w", err)
		}
	}
	return agents, nil
}

// GetNotificationAgent returns one agent's stored config, or an empty JSON
// object if it has never been saved.
func (r *Repository) GetNotificationAgent(ctx context.Context, agentID string) (json.RawMessage, error) {
	agents, err := r.GetNotificationAgents(ctx)
	if err != nil {
		return nil, err
	}
	if cfg, ok := agents[agentID]; ok {
		return cfg, nil
	}
	return json.RawMessage(`{}`), nil
}

// SetNotificationAgent persists one agent's whole config object, a
// read-modify-write into the shared notification_agents JSONB map - same
// pattern as UpdatePlexLibraryEnabled's read-modify-write of
// plex_libraries.
func (r *Repository) SetNotificationAgent(ctx context.Context, agentID string, config json.RawMessage) error {
	agents, err := r.GetNotificationAgents(ctx)
	if err != nil {
		return err
	}
	agents[agentID] = config
	raw, err := json.Marshal(agents)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(ctx, `UPDATE app_settings SET notification_agents = $1 WHERE id = TRUE`, raw)
	return err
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

// UserSettings is Settings > Users (#270, #273), ported from the user-
// related fields of Seerr's MainSettings (localLogin, newPlexLogin,
// newJellyfinLogin, defaultPermissions, movieQuotaLimit/Days,
// tvQuotaLimit/Days): the sign-in policy, the permissions every newly
// created user starts with, and the global default request quotas.
type UserSettings struct {
	LocalLogin         bool
	NewPlexLogin       bool
	NewJellyfinLogin   bool
	DefaultPermissions int64
	MovieQuotaLimit    int
	MovieQuotaDays     int
	TVQuotaLimit       int
	TVQuotaDays        int
}

func (r *Repository) GetUserSettings(ctx context.Context) (*UserSettings, error) {
	var u UserSettings
	err := r.db.QueryRow(ctx, `
		SELECT local_login, new_plex_login, new_jellyfin_login, default_permissions,
		       movie_quota_limit, movie_quota_days, tv_quota_limit, tv_quota_days
		FROM app_settings WHERE id = TRUE`).
		Scan(&u.LocalLogin, &u.NewPlexLogin, &u.NewJellyfinLogin, &u.DefaultPermissions,
			&u.MovieQuotaLimit, &u.MovieQuotaDays, &u.TVQuotaLimit, &u.TVQuotaDays)
	return &u, err
}

// UpdateUserSettings replaces the whole Settings > Users row.
func (r *Repository) UpdateUserSettings(ctx context.Context, u UserSettings) error {
	_, err := r.db.Exec(ctx, `
		UPDATE app_settings SET local_login = $1, new_plex_login = $2, new_jellyfin_login = $3,
			default_permissions = $4, movie_quota_limit = $5, movie_quota_days = $6,
			tv_quota_limit = $7, tv_quota_days = $8
		WHERE id = TRUE`,
		u.LocalLogin, u.NewPlexLogin, u.NewJellyfinLogin, u.DefaultPermissions,
		u.MovieQuotaLimit, u.MovieQuotaDays, u.TVQuotaLimit, u.TVQuotaDays)
	return err
}
