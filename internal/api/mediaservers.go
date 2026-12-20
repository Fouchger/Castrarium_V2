// Settings > Media Servers (issue #29/#30), ported from Seerr's
// server/routes/settings/index.ts '/plex', '/plex/devices/servers',
// '/plex/library/:libraryId', '/plex/library/sync', and '/jellyfin' routes
// (MIT). Mounted under /settings/media-servers in settings.go's
// mountSettings, same ManageSettings gate as the rest of Settings >
// General.
//
// Deviation (wiki rule 1): Seerr always uses a hardcoded "owner" user
// (id === 1)'s Plex token for every server-side Plex call here, same as
// users.go's handleUsersImportFromPlex. Castrarium has no single hardcoded
// owner id, so it uses s.users.GetOwner instead.
//
// Deviation (wiki rule 1): Jellyfin/Emby has no real client (see
// internal/plexserver - there's no internal/jellyfinserver). PUT
// /settings/media-servers saves Jellyfin/Emby's url/apiKey fields but
// never attempts to connect, and always reports connectable: false with
// an explanatory note - unlike Plex, which only reports success once
// GetStatus actually reaches the server.
//
// Not ported: Seerr's GET/POST /plex/sync (the full content-library scan
// job) - that's Phase 6/7's job (Movies/Series library sync into
// Castrarium's own media database, which doesn't exist yet). This file is
// about configuring which server and libraries to use, not scanning
// content.
package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/Fouchger/Castrarium/internal/auth"
	"github.com/Fouchger/Castrarium/internal/plexserver"
	"github.com/Fouchger/Castrarium/internal/settings"
)

const (
	// plexConnectTimeout bounds an explicit "connect"/sync action against
	// a user-provided Plex server - longer than the reachability check
	// below since it's a one-off action the admin is actively waiting on.
	plexConnectTimeout = 10 * time.Second
	// plexReachabilityTimeout bounds each per-connection liveness check in
	// the device picker (issue #29/#30 calls for "a short timeout, e.g.
	// 3-5s") - several of these can run per device, so it stays short.
	plexReachabilityTimeout = 4 * time.Second
)

const noJellyfinClientNote = "Jellyfin/Emby support isn't built yet - these settings are saved, but Castrarium can't connect to a Jellyfin/Emby server, list its libraries, or verify this is even a reachable server."

type mediaServerLibraryResponse struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Enabled bool   `json:"enabled"`
}

func mediaServerLibrariesResponse(libs []settings.MediaServerLibrary) []mediaServerLibraryResponse {
	result := make([]mediaServerLibraryResponse, 0, len(libs))
	for _, l := range libs {
		result = append(result, mediaServerLibraryResponse{ID: l.ID, Name: l.Name, Type: l.Type, Enabled: l.Enabled})
	}
	return result
}

type plexSettingsResponse struct {
	IP         string                       `json:"ip"`
	Port       int                          `json:"port"`
	UseSSL     bool                         `json:"useSsl"`
	WebAppURL  string                       `json:"webAppUrl"`
	MachineID  string                       `json:"machineId"`
	ServerName string                       `json:"serverName"`
	Libraries  []mediaServerLibraryResponse `json:"libraries"`
}

type tautulliSettingsResponse struct {
	Hostname    string `json:"hostname"`
	Port        int    `json:"port"`
	UseSSL      bool   `json:"useSsl"`
	URLBase     string `json:"urlBase"`
	APIKey      string `json:"apiKey"`
	ExternalURL string `json:"externalUrl"`
}

type jellyfinSettingsResponse struct {
	URL         string                       `json:"url"`
	APIKey      string                       `json:"apiKey"`
	ServerName  string                       `json:"serverName"`
	Libraries   []mediaServerLibraryResponse `json:"libraries"`
	Connectable bool                         `json:"connectable"`
	Note        string                       `json:"note"`
}

type mediaServersResponseBody struct {
	MediaServerType string                   `json:"mediaServerType"`
	Plex            plexSettingsResponse     `json:"plex"`
	Jellyfin        jellyfinSettingsResponse `json:"jellyfin"`
	Tautulli        tautulliSettingsResponse `json:"tautulli"`
}

func buildMediaServersResponse(m *settings.MediaServers) mediaServersResponseBody {
	return mediaServersResponseBody{
		MediaServerType: m.Type,
		Plex: plexSettingsResponse{
			IP:         m.PlexIP,
			Port:       m.PlexPort,
			UseSSL:     m.PlexUseSSL,
			WebAppURL:  m.PlexWebAppURL,
			MachineID:  m.PlexMachineID,
			ServerName: m.PlexServerName,
			Libraries:  mediaServerLibrariesResponse(m.PlexLibraries),
		},
		Jellyfin: jellyfinSettingsResponse{
			URL:         m.JellyfinURL,
			APIKey:      m.JellyfinAPIKey,
			ServerName:  m.JellyfinServerName,
			Libraries:   mediaServerLibrariesResponse(m.JellyfinLibraries),
			Connectable: false,
			Note:        noJellyfinClientNote,
		},
		Tautulli: tautulliSettingsResponse{
			Hostname:    m.TautulliHostname,
			Port:        m.TautulliPort,
			UseSSL:      m.TautulliUseSSL,
			URLBase:     m.TautulliURLBase,
			APIKey:      m.TautulliAPIKey,
			ExternalURL: m.TautulliExternalURL,
		},
	}
}

func (s *Server) handleMediaServersGet(w http.ResponseWriter, r *http.Request) {
	m, err := s.settings.GetMediaServers(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load settings.")
		return
	}
	writeJSON(w, http.StatusOK, buildMediaServersResponse(m))
}

type mediaServersPlexUpdate struct {
	IP        *string `json:"ip"`
	Port      *int    `json:"port"`
	UseSSL    *bool   `json:"useSsl"`
	WebAppURL *string `json:"webAppUrl"`
}

type mediaServersJellyfinUpdate struct {
	URL    *string `json:"url"`
	APIKey *string `json:"apiKey"`
}

type mediaServersTautulliUpdate struct {
	Hostname    *string `json:"hostname"`
	Port        *int    `json:"port"`
	UseSSL      *bool   `json:"useSsl"`
	URLBase     *string `json:"urlBase"`
	APIKey      *string `json:"apiKey"`
	ExternalURL *string `json:"externalUrl"`
}

// mediaServersUpdate is a partial update, same discipline as
// generalSettingsUpdate: a field (or whole sub-object) absent from the
// request body leaves that setting untouched, so the server-type
// selector, the Plex connect action, the Jellyfin/Emby save action, and
// the Tautulli save action never blank each other's fields.
type mediaServersUpdate struct {
	MediaServerType *string                     `json:"mediaServerType"`
	Plex            *mediaServersPlexUpdate     `json:"plex"`
	Jellyfin        *mediaServersJellyfinUpdate `json:"jellyfin"`
	Tautulli        *mediaServersTautulliUpdate `json:"tautulli"`
}

// handleMediaServersPut saves the provided fields and, if any Plex
// connection field was provided, attempts to connect to that server with
// the instance owner's Plex token - ported from Seerr's POST /plex, which
// does the save-then-connect-then-persist-identity sequence in one
// request the same way.
func (s *Server) handleMediaServersPut(w http.ResponseWriter, r *http.Request) {
	var body mediaServersUpdate
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body.")
		return
	}

	ctx := r.Context()

	update := settings.MediaServersUpdate{Type: body.MediaServerType}
	attemptPlexConnect := false
	if body.Plex != nil {
		update.PlexIP, update.PlexPort, update.PlexUseSSL, update.PlexWebAppURL =
			body.Plex.IP, body.Plex.Port, body.Plex.UseSSL, body.Plex.WebAppURL
		attemptPlexConnect = body.Plex.IP != nil || body.Plex.Port != nil || body.Plex.UseSSL != nil
	}
	if body.Jellyfin != nil {
		update.JellyfinURL, update.JellyfinAPIKey = body.Jellyfin.URL, body.Jellyfin.APIKey
	}

	if err := s.settings.UpdateMediaServers(ctx, update); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to save settings.")
		return
	}

	if body.Tautulli != nil {
		tautulli := settings.TautulliUpdate{
			Hostname:    body.Tautulli.Hostname,
			Port:        body.Tautulli.Port,
			UseSSL:      body.Tautulli.UseSSL,
			URLBase:     body.Tautulli.URLBase,
			APIKey:      body.Tautulli.APIKey,
			ExternalURL: body.Tautulli.ExternalURL,
		}
		if err := s.settings.UpdateTautulli(ctx, tautulli); err != nil {
			writeError(w, http.StatusInternalServerError, "Unable to save Tautulli settings.")
			return
		}
	}

	if attemptPlexConnect {
		owner, err := s.users.GetOwner(ctx)
		if err != nil || owner.PlexToken == nil || *owner.PlexToken == "" {
			writeError(w, http.StatusBadRequest, "The owner account has no linked Plex token.")
			return
		}

		m, err := s.settings.GetMediaServers(ctx)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Unable to load settings.")
			return
		}

		client := plexserver.New(m.PlexIP, m.PlexPort, m.PlexUseSSL, *owner.PlexToken, plexConnectTimeout)
		machineID, name, err := client.GetStatus(ctx)
		if err != nil {
			writeError(w, http.StatusBadGateway, "Unable to connect to Plex. Check the IP, port and SSL settings, and that the server is reachable from Castrarium.")
			return
		}
		if err := s.settings.SetPlexConnection(ctx, machineID, name); err != nil {
			writeError(w, http.StatusInternalServerError, "Unable to save the Plex connection.")
			return
		}
	}

	m, err := s.settings.GetMediaServers(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load settings.")
		return
	}
	writeJSON(w, http.StatusOK, buildMediaServersResponse(m))
}

type plexDeviceConnectionResponse struct {
	Protocol string `json:"protocol"`
	Address  string `json:"address"`
	// Host is what Castrarium should actually dial: the plex.direct
	// hostname from Plex's own "uri" field for a secure connection (its
	// TLS certificate is issued for that hostname, not the bare Address),
	// or Address itself for an unencrypted connection. Selecting a server
	// in the UI should save this value as the connection's IP/hostname,
	// not Address, so a later connect/sync doesn't fail certificate
	// verification that the reachability check already passed.
	Host      string `json:"host"`
	Port      int    `json:"port"`
	Local     bool   `json:"local"`
	Reachable bool   `json:"reachable"`
}

type plexDeviceResponse struct {
	Name             string                         `json:"name"`
	Product          string                         `json:"product"`
	ClientIdentifier string                         `json:"clientIdentifier"`
	Connections      []plexDeviceConnectionResponse `json:"connections"`
}

// handleMediaServersPlexDevices lists the owner's owned Plex Media Server
// devices from plex.tv, each connection live-tested for reachability -
// ported from Seerr's GET /plex/devices/servers.
func (s *Server) handleMediaServersPlexDevices(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	owner, err := s.users.GetOwner(ctx)
	if err != nil || owner.PlexToken == nil || *owner.PlexToken == "" {
		writeError(w, http.StatusBadRequest, "The owner account has no linked Plex token.")
		return
	}

	devices, err := auth.GetDevices(*owner.PlexToken)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to retrieve the Plex server list.")
		return
	}

	result := make([]plexDeviceResponse, 0, len(devices))
	for _, d := range devices {
		dr := plexDeviceResponse{Name: d.Name, Product: d.Product, ClientIdentifier: d.ClientIdentifier}
		for _, c := range d.Connections {
			host := c.Host()
			client := plexserver.New(host, c.Port, c.Protocol == "https", *owner.PlexToken, plexReachabilityTimeout)
			_, _, statusErr := client.GetStatus(ctx)
			dr.Connections = append(dr.Connections, plexDeviceConnectionResponse{
				Protocol:  c.Protocol,
				Address:   c.Address,
				Host:      host,
				Port:      c.Port,
				Local:     c.Local,
				Reachable: statusErr == nil,
			})
		}
		result = append(result, dr)
	}

	writeJSON(w, http.StatusOK, result)
}

// handleMediaServersPlexLibraryToggle flips one library's enabled flag -
// ported from Seerr's PUT /plex/library/:libraryId.
func (s *Server) handleMediaServersPlexLibraryToggle(w http.ResponseWriter, r *http.Request) {
	libraryID := chi.URLParam(r, "libraryId")

	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body.")
		return
	}

	ctx := r.Context()
	ok, err := s.settings.UpdatePlexLibraryEnabled(ctx, libraryID, body.Enabled)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to update the library.")
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "Library does not exist.")
		return
	}

	m, err := s.settings.GetMediaServers(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load settings.")
		return
	}
	writeJSON(w, http.StatusOK, buildMediaServersResponse(m))
}

// handleMediaServersPlexLibrariesSync connects to the currently-configured
// Plex server and refreshes the stored library list, preserving each
// library's existing enabled flag - ported from Seerr's
// POST /plex/library/sync (via PlexAPI.syncLibraries).
func (s *Server) handleMediaServersPlexLibrariesSync(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	m, err := s.settings.GetMediaServers(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load settings.")
		return
	}
	if m.PlexIP == "" {
		writeError(w, http.StatusBadRequest, "Plex is not configured yet.")
		return
	}

	owner, err := s.users.GetOwner(ctx)
	if err != nil || owner.PlexToken == nil || *owner.PlexToken == "" {
		writeError(w, http.StatusBadRequest, "The owner account has no linked Plex token.")
		return
	}

	client := plexserver.New(m.PlexIP, m.PlexPort, m.PlexUseSSL, *owner.PlexToken, plexConnectTimeout)
	libraries, err := client.GetLibraries(ctx)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Unable to reach the configured Plex server.")
		return
	}

	existingEnabled := make(map[string]bool, len(m.PlexLibraries))
	for _, l := range m.PlexLibraries {
		existingEnabled[l.ID] = l.Enabled
	}

	updated := make([]settings.MediaServerLibrary, 0, len(libraries))
	for _, l := range libraries {
		updated = append(updated, settings.MediaServerLibrary{
			ID:      l.ID,
			Name:    l.Name,
			Type:    l.Type,
			Enabled: existingEnabled[l.ID],
		})
	}

	if err := s.settings.SetPlexLibraries(ctx, updated); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to save the library list.")
		return
	}

	m, err = s.settings.GetMediaServers(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load settings.")
		return
	}
	writeJSON(w, http.StatusOK, buildMediaServersResponse(m))
}
