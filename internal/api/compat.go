// Seerr-compatible read endpoints, shaped after Seerr's seerr-api.yml (MIT),
// so Seerr-aware clients can detect and sign in to Castrarium. They are
// views over the same data as Castrarium's own routes.
//
// Deviation: user ids are UUID strings, not Seerr's integers, and
// /settings/main is read-only (change settings through /settings/general and
// /settings/users).
package api

import (
	"net/http"

	"github.com/Fouchger/Castrarium/internal/permission"
)

// Seerr's MediaServerType enum.
var mediaServerTypeIDs = map[string]int{"plex": 1, "jellyfin": 2, "emby": 3}

const mediaServerNotConfigured = 4

func (s *Server) publicSettings(r *http.Request) (map[string]any, error) {
	ctx := r.Context()
	g, err := s.settings.GetGeneral(ctx)
	if err != nil {
		return nil, err
	}
	us, err := s.settings.GetUserSettings(ctx)
	if err != nil {
		return nil, err
	}
	ms, err := s.settings.GetMediaServers(ctx)
	if err != nil {
		return nil, err
	}
	count, err := s.users.Count(ctx)
	if err != nil {
		return nil, err
	}
	serverType, ok := mediaServerTypeIDs[ms.Type]
	if !ok {
		serverType = mediaServerNotConfigured
	}
	title := g.AppTitle
	if title == "" {
		title = "Castrarium"
	}
	return map[string]any{
		"initialized":      count > 0,
		"applicationTitle": title,
		"applicationUrl":   g.AppURL,
		"localLogin":       us.LocalLogin,
		"mediaServerLogin": serverType != mediaServerNotConfigured,
		"mediaServerType":  serverType,
		"newPlexLogin":     us.NewPlexLogin,
	}, nil
}

func (s *Server) handleSettingsPublic(w http.ResponseWriter, r *http.Request) {
	out, err := s.publicSettings(r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load settings.")
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleSettingsMain(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if !permission.Has(u.Permissions, int64(permission.ManageSettings)) {
		writeError(w, http.StatusForbidden, "You do not have permission to view settings.")
		return
	}
	ctx := r.Context()
	g, err := s.settings.GetGeneral(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load settings.")
		return
	}
	us, err := s.settings.GetUserSettings(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load settings.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"apiKey":             g.APIKey,
		"applicationTitle":   g.AppTitle,
		"applicationUrl":     g.AppURL,
		"defaultPermissions": us.DefaultPermissions,
		"localLogin":         us.LocalLogin,
		"newPlexLogin":       us.NewPlexLogin,
		"defaultQuotas": map[string]any{
			"movie": map[string]any{"quotaLimit": us.MovieQuotaLimit, "quotaDays": us.MovieQuotaDays},
			"tv":    map[string]any{"quotaLimit": us.TVQuotaLimit, "quotaDays": us.TVQuotaDays},
		},
	})
}
