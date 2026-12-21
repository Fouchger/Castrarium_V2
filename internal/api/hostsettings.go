// Settings > General host, proxy and logging sections (#280), after
// Sonarr's HostSettings, ProxySettings and LoggingSettings (GPL-3.0).
// Admin only: these decide where outbound traffic goes.
package api

import (
	"encoding/json"
	"net/http"

	"github.com/Fouchger/Castrarium/internal/hostconfig"
)

type hostSettingsResponse struct {
	hostconfig.Config
	HasProxyPassword bool                 `json:"hasProxyPassword"`
	Overrides        hostconfig.Overrides `json:"overrides"`
	RestartRequired  bool                 `json:"restartRequired"`
}

func hostResponse(c hostconfig.Config) hostSettingsResponse {
	restart := hostconfig.RestartRequired(c)
	hasPassword := c.ProxyPassword != ""
	c.ProxyPassword = "" // write-only
	return hostSettingsResponse{Config: c, HasProxyPassword: hasPassword, Overrides: hostconfig.EnvOverrides(), RestartRequired: restart}
}

func (s *Server) handleSettingsHostGet(w http.ResponseWriter, r *http.Request) {
	c, err := hostconfig.Load(r.Context(), s.db)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load settings.")
		return
	}
	writeJSON(w, http.StatusOK, hostResponse(c))
}

func (s *Server) handleSettingsHostPut(w http.ResponseWriter, r *http.Request) {
	old, err := hostconfig.Load(r.Context(), s.db)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load settings.")
		return
	}
	next := old
	next.ProxyPassword = ""
	if err := json.NewDecoder(r.Body).Decode(&next); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid settings.")
		return
	}
	// A blank password keeps the stored one, but only for the same proxy and
	// user, so it is never sent somewhere it wasn't entered for.
	if next.ProxyPassword == "" && next.ProxyUsername != "" && next.ProxyUsername == old.ProxyUsername &&
		next.ProxyHostname == old.ProxyHostname && next.ProxyPort == old.ProxyPort {
		next.ProxyPassword = old.ProxyPassword
	}
	if err := next.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := hostconfig.Save(r.Context(), s.db, next); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to save settings.")
		return
	}
	writeJSON(w, http.StatusOK, hostResponse(next))
}

// restartRequired feeds /status (a Seerr field).
func (s *Server) restartRequired(r *http.Request) bool {
	c, err := hostconfig.Load(r.Context(), s.db)
	return err == nil && hostconfig.RestartRequired(c)
}
