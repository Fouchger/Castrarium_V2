// Route structure ported from Seerr's server/routes/settings/index.ts sub-
// router mount in server/routes/index.ts (MIT): one /settings sub-router
// with a path per subsection. User management has its own top-level
// /users routes (see users.go); the rest are scaffolded here per the
// Settings subsections in the wiki's Pages-and-Subpages table.
//
// GET/PUT /settings/general is real (issue #27/#28), but scoped for now
// to just the one field Castrarium actually needs persisted: a
// self-supplied TMDB API key, so a self-hoster can set their own key
// through the UI instead of an env var/deployment file (see the TMDB API
// Terms of Use: the license is non-transferable/non-sublicensable, so
// Castrarium can't ship one shared key - each instance needs its own).
// App name/locale/region/other general preferences aren't modeled yet;
// extend General in internal/settings when they are.
package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/Fouchger/Castrarium/internal/permission"
)

func (s *Server) mountSettings(r chi.Router) {
	r.Route("/settings", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(s.requirePermission(int64(permission.ManageSettings)))
			r.Get("/general", s.handleSettingsGeneralGet)
			r.Put("/general", s.handleSettingsGeneralPut)
		})
		r.Get("/notifications", scaffold("settings.notifications"))
		r.Get("/media-servers", scaffold("settings.mediaServers"))
		r.Post("/media-servers/test", scaffold("settings.mediaServers.test"))
		r.Get("/about", scaffold("settings.about"))
	})
}

type generalSettingsResponse struct {
	TMDBAPIKey string `json:"tmdbApiKey"`
}

func (s *Server) handleSettingsGeneralGet(w http.ResponseWriter, r *http.Request) {
	g, err := s.settings.GetGeneral(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load settings.")
		return
	}
	writeJSON(w, http.StatusOK, generalSettingsResponse{TMDBAPIKey: g.TMDBAPIKey})
}

func (s *Server) handleSettingsGeneralPut(w http.ResponseWriter, r *http.Request) {
	var body generalSettingsResponse
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body.")
		return
	}

	if err := s.settings.UpdateGeneral(r.Context(), body.TMDBAPIKey); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to save settings.")
		return
	}

	writeJSON(w, http.StatusOK, body)
}
