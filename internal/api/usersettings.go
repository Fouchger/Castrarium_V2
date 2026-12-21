// Settings > Users (#270, #273), ported from the user-related fields of
// Seerr's /settings/main: sign-in policy, default permissions for new
// users, and global default request quotas.
package api

import (
	"encoding/json"
	"net/http"

	"github.com/Fouchger/Castrarium/internal/permission"
	"github.com/Fouchger/Castrarium/internal/settings"
)

type userSettingsPayload struct {
	LocalLogin         bool  `json:"localLogin"`
	NewPlexLogin       bool  `json:"newPlexLogin"`
	NewJellyfinLogin   bool  `json:"newJellyfinLogin"`
	DefaultPermissions int64 `json:"defaultPermissions"`
	MovieQuotaLimit    int   `json:"movieQuotaLimit"`
	MovieQuotaDays     int   `json:"movieQuotaDays"`
	TVQuotaLimit       int   `json:"tvQuotaLimit"`
	TVQuotaDays        int   `json:"tvQuotaDays"`
}

func userSettingsToPayload(u *settings.UserSettings) userSettingsPayload {
	return userSettingsPayload{
		LocalLogin: u.LocalLogin, NewPlexLogin: u.NewPlexLogin, NewJellyfinLogin: u.NewJellyfinLogin,
		DefaultPermissions: u.DefaultPermissions,
		MovieQuotaLimit:    u.MovieQuotaLimit, MovieQuotaDays: u.MovieQuotaDays,
		TVQuotaLimit: u.TVQuotaLimit, TVQuotaDays: u.TVQuotaDays,
	}
}

func (s *Server) handleSettingsUsersGet(w http.ResponseWriter, r *http.Request) {
	u, err := s.settings.GetUserSettings(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load settings.")
		return
	}
	writeJSON(w, http.StatusOK, userSettingsToPayload(u))
}

func (s *Server) handleSettingsUsersPut(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	cur, err := s.settings.GetUserSettings(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load settings.")
		return
	}

	// Start from the saved values so a partial body changes only what it names.
	body := userSettingsToPayload(cur)
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body.")
		return
	}

	for _, n := range []int{body.MovieQuotaLimit, body.MovieQuotaDays, body.TVQuotaLimit, body.TVQuotaDays} {
		if n < 0 || n > 100000 {
			writeError(w, http.StatusBadRequest, "Quota values must be between 0 and 100000.")
			return
		}
	}
	// Default permissions may not grant more than the saver holds, and may not
	// make every new user an admin by accident.
	requester, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if !canMakePermissionsChange(body.DefaultPermissions, requester) {
		writeError(w, http.StatusForbidden, "You do not have permission to grant this level of access.")
		return
	}
	if permission.Has(body.DefaultPermissions, int64(permission.Admin)) && !requester.IsOwner {
		writeError(w, http.StatusForbidden, "Only the instance owner can make admin a default permission.")
		return
	}
	// Turning local sign-in off must not strand an instance with no other way in.
	if !body.LocalLogin && !body.NewPlexLogin && !body.NewJellyfinLogin && cur.LocalLogin {
		// Existing Plex/Jellyfin accounts can still sign in; only block when
		// no media server is configured to sign in with.
		ms, err := s.settings.GetMediaServers(ctx)
		if err != nil || ms.Type == "" {
			writeError(w, http.StatusBadRequest, "Configure a media server before disabling local sign-in.")
			return
		}
	}

	if err := s.settings.UpdateUserSettings(ctx, settings.UserSettings{
		LocalLogin: body.LocalLogin, NewPlexLogin: body.NewPlexLogin, NewJellyfinLogin: body.NewJellyfinLogin,
		DefaultPermissions: body.DefaultPermissions,
		MovieQuotaLimit:    body.MovieQuotaLimit, MovieQuotaDays: body.MovieQuotaDays,
		TVQuotaLimit: body.TVQuotaLimit, TVQuotaDays: body.TVQuotaDays,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to save settings.")
		return
	}
	saved, err := s.settings.GetUserSettings(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load settings.")
		return
	}
	writeJSON(w, http.StatusOK, userSettingsToPayload(saved))
}
