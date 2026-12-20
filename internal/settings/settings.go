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
	PlexMachineID  string
	PlexServerName string
	PlexLibraries  []MediaServerLibrary

	JellyfinURL        string
	JellyfinAPIKey     string
	JellyfinServerName string
	JellyfinLibraries  []MediaServerLibrary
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
		SELECT media_server_type, plex_ip, plex_port, plex_use_ssl, plex_machine_id, plex_server_name, plex_libraries,
		       jellyfin_url, jellyfin_api_key, jellyfin_server_name, jellyfin_libraries
		FROM app_settings WHERE id = TRUE`).
		Scan(&m.Type, &m.PlexIP, &m.PlexPort, &m.PlexUseSSL, &m.PlexMachineID, &m.PlexServerName, &plexLibs,
			&m.JellyfinURL, &m.JellyfinAPIKey, &m.JellyfinServerName, &jellyfinLibs)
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

// UpdateMediaServers applies a partial update: only non-nil fields are
// set, same partial-update discipline as UpdateGeneral, so the server-type
// selector, the Plex connect action, and the Jellyfin/Emby save action
// never blank each other's fields.
func (r *Repository) UpdateMediaServers(ctx context.Context, mediaServerType, plexIP *string, plexPort *int, plexUseSSL *bool, jellyfinURL, jellyfinAPIKey *string) error {
	if mediaServerType != nil {
		if _, err := r.db.Exec(ctx, `UPDATE app_settings SET media_server_type = $1 WHERE id = TRUE`, *mediaServerType); err != nil {
			return err
		}
	}
	if plexIP != nil {
		if _, err := r.db.Exec(ctx, `UPDATE app_settings SET plex_ip = $1 WHERE id = TRUE`, *plexIP); err != nil {
			return err
		}
	}
	if plexPort != nil {
		if _, err := r.db.Exec(ctx, `UPDATE app_settings SET plex_port = $1 WHERE id = TRUE`, *plexPort); err != nil {
			return err
		}
	}
	if plexUseSSL != nil {
		if _, err := r.db.Exec(ctx, `UPDATE app_settings SET plex_use_ssl = $1 WHERE id = TRUE`, *plexUseSSL); err != nil {
			return err
		}
	}
	if jellyfinURL != nil {
		if _, err := r.db.Exec(ctx, `UPDATE app_settings SET jellyfin_url = $1 WHERE id = TRUE`, *jellyfinURL); err != nil {
			return err
		}
	}
	if jellyfinAPIKey != nil {
		if _, err := r.db.Exec(ctx, `UPDATE app_settings SET jellyfin_api_key = $1 WHERE id = TRUE`, *jellyfinAPIKey); err != nil {
			return err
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
