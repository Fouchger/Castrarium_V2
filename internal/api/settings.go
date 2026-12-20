// Route structure ported from Seerr's server/routes/settings/index.ts sub-
// router mount in server/routes/index.ts (MIT): one /settings sub-router
// with a path per subsection. User management has its own top-level
// /users routes (see users.go); the rest are scaffolded here per the
// Settings subsections in the wiki's Pages-and-Subpages table.
//
// GET/PUT /settings/general is real (issue #27/#28): TMDB API key (#185),
// Application Title and Application URL, and a read-only Castrarium API
// key with its own regenerate endpoint (all from Seerr's own General
// settings). Locale, Discover Region, Streaming Region and the other
// Discover/Blocklist-dependent fields on Seerr's General page aren't
// modeled - see THIRD_PARTY_LICENSES/seerr/NOTICE.md for why each is
// deferred (most need Phase 3's Discover; Locale needs an i18n framework
// this project hasn't scoped at all yet).
//
// /settings/media-servers is also real (issue #29/#30) - its handlers
// live in mediaservers.go, mounted here alongside General since both
// share the same ManageSettings gate.
package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/Fouchger/Castrarium/internal/permission"
	"github.com/Fouchger/Castrarium/internal/settings"
)

func (s *Server) mountSettings(r chi.Router) {
	r.Route("/settings", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(s.requirePermission(int64(permission.ManageSettings)))
			r.Get("/general", s.handleSettingsGeneralGet)
			r.Put("/general", s.handleSettingsGeneralPut)
			r.Post("/general/regenerate-api-key", s.handleSettingsRegenerateAPIKey)
			r.Get("/media-servers", s.handleMediaServersGet)
			r.Put("/media-servers", s.handleMediaServersPut)
			r.Get("/media-servers/plex/devices", s.handleMediaServersPlexDevices)
			r.Put("/media-servers/plex/libraries/{libraryId}", s.handleMediaServersPlexLibraryToggle)
			r.Post("/media-servers/plex/libraries/sync", s.handleMediaServersPlexLibrariesSync)
			r.Get("/notifications", s.handleNotificationAgentsGet)
			r.Get("/notifications/{agentId}", s.handleNotificationAgentGet)
			r.Put("/notifications/{agentId}", s.handleNotificationAgentPut)
			r.Post("/notifications/{agentId}/test", s.handleNotificationAgentTest)
			r.Post("/notifications/email/oauth/microsoft/device/start", s.handleMicrosoftOAuthDeviceStart)
			r.Post("/notifications/email/oauth/microsoft/device/poll", s.handleMicrosoftOAuthDevicePoll)
			r.Post("/notifications/email/oauth/microsoft/disconnect", s.handleMicrosoftOAuthDisconnect)
			r.Get("/notifications/email/oauth/google/start", s.handleGoogleOAuthStart)
			r.Post("/notifications/email/oauth/google/disconnect", s.handleGoogleOAuthDisconnect)
		})
		// Google's OAuth callback (issue #235) is the one exception to this
		// group's ManageSettings gate - see handleGoogleOAuthCallback's
		// header comment for why. Microsoft's device code flow (issue #237)
		// has no browser callback at all - start/poll/disconnect are all
		// ordinary ManageSettings-gated JSON endpoints above.
		r.Get("/notifications/email/oauth/google/callback", s.handleGoogleOAuthCallback)
		r.Get("/about", scaffold("settings.about"))
	})
}

type generalSettingsResponse struct {
	TMDBAPIKey string `json:"tmdbApiKey"`
	AppTitle   string `json:"appTitle"`
	AppURL     string `json:"appUrl"`
	APIKey     string `json:"apiKey"`
}

func generalResponse(g *settings.General) generalSettingsResponse {
	return generalSettingsResponse{TMDBAPIKey: g.TMDBAPIKey, AppTitle: g.AppTitle, AppURL: g.AppURL, APIKey: g.APIKey}
}

func (s *Server) handleSettingsGeneralGet(w http.ResponseWriter, r *http.Request) {
	g, err := s.settings.GetGeneral(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load settings.")
		return
	}
	writeJSON(w, http.StatusOK, generalResponse(g))
}

// handleSettingsRegenerateAPIKey issues a new Castrarium API key,
// invalidating the previous one, ported from Seerr's
// POST /settings/main/regenerate.
func (s *Server) handleSettingsRegenerateAPIKey(w http.ResponseWriter, r *http.Request) {
	if _, err := s.settings.RegenerateAPIKey(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to regenerate the API key.")
		return
	}

	g, err := s.settings.GetGeneral(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load settings.")
		return
	}
	writeJSON(w, http.StatusOK, generalResponse(g))
}

// generalSettingsUpdate is a partial update: a field absent from the
// request body leaves that setting untouched, so Settings > General's
// independent widgets (TMDB key, Application Title/URL) can each save
// without blanking the others.
type generalSettingsUpdate struct {
	TMDBAPIKey *string `json:"tmdbApiKey"`
	AppTitle   *string `json:"appTitle"`
	AppURL     *string `json:"appUrl"`
}

func (s *Server) handleSettingsGeneralPut(w http.ResponseWriter, r *http.Request) {
	var body generalSettingsUpdate
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body.")
		return
	}

	if body.AppTitle != nil {
		trimmed := strings.TrimSpace(*body.AppTitle)
		if trimmed == "" {
			trimmed = "Castrarium"
		}
		body.AppTitle = &trimmed
	}
	if body.AppURL != nil {
		trimmed := strings.TrimSpace(*body.AppURL)
		body.AppURL = &trimmed
	}

	if err := s.settings.UpdateGeneral(r.Context(), body.TMDBAPIKey, body.AppTitle, body.AppURL); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to save settings.")
		return
	}

	g, err := s.settings.GetGeneral(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load settings.")
		return
	}
	writeJSON(w, http.StatusOK, generalResponse(g))
}
