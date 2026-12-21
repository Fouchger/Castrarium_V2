// Package plexserver talks to a specific Plex Media Server (as opposed to
// plex.tv itself, see internal/auth/plextv.go) for Settings > Media
// Servers (issue #29/#30): connecting to a configured server and listing
// its libraries. Ported from Seerr's server/api/plexapi.ts PlexAPI class
// (MIT) - same base-URL-from-ip/port/useSsl and X-Plex-* header
// construction, trimmed to the two calls this issue needs (getStatus,
// getLibraries/syncLibraries); library-contents/metadata/recently-added
// calls belong to Phase 6/7's actual content scan, not this one.
package plexserver

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Client talks to one Plex Media Server, identified by ip/port/useSSL,
// using a Plex auth token (the instance owner's, per issue #29/#30's
// scope decision - there's no separate service-account concept).
type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

// New returns a Client for the Plex Media Server at ip:port. timeout
// bounds every request made through it - callers doing a live
// reachability check (Settings > Media Servers' device picker) should
// pass something short (a few seconds); callers doing a real connect/sync
// can pass a more generous value.
func New(ip string, port int, useSSL bool, token string, timeout time.Duration) *Client {
	protocol := "http"
	if useSSL {
		protocol = "https"
	}
	return &Client{
		baseURL: fmt.Sprintf("%s://%s:%d", protocol, ip, port),
		token:   token,
		http:    &http.Client{Timeout: timeout},
	}
}

func (c *Client) newRequest(ctx context.Context, path string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Plex-Token", c.token)
	req.Header.Set("X-Plex-Client-Identifier", "castrarium")
	req.Header.Set("X-Plex-Product", "Castrarium")
	req.Header.Set("X-Plex-Device-Name", "Castrarium")
	req.Header.Set("X-Plex-Platform", "Castrarium")
	req.Header.Set("Accept", "application/json")
	return req, nil
}

type statusResponse struct {
	MediaContainer struct {
		MachineIdentifier string `json:"machineIdentifier"`
		FriendlyName      string `json:"friendlyName"`
	} `json:"MediaContainer"`
}

// GetStatus calls GET / and returns the server's machine identifier and
// friendly name, used both as a live reachability check (Settings > Media
// Servers' device picker) and to confirm/identify a server on connect.
func (c *Client) GetStatus(ctx context.Context) (machineID, friendlyName string, err error) {
	req, err := c.newRequest(ctx, "/")
	if err != nil {
		return "", "", err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("calling plex server: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("plex server returned %d", resp.StatusCode)
	}

	var body statusResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", "", fmt.Errorf("decoding plex server response: %w", err)
	}
	if body.MediaContainer.MachineIdentifier == "" {
		return "", "", fmt.Errorf("plex server response missing machineIdentifier")
	}

	return body.MediaContainer.MachineIdentifier, body.MediaContainer.FriendlyName, nil
}

// Library is one Plex library section, filtered to the kinds Castrarium
// can use (movie/show libraries with a real metadata agent), same filter
// Seerr's syncLibraries applies before persisting.
type Library struct {
	ID   string
	Name string
	Type string // "movie" | "show"
}

type librariesResponse struct {
	MediaContainer struct {
		Directory []struct {
			Key   string `json:"key"`
			Title string `json:"title"`
			Type  string `json:"type"`
			Agent string `json:"agent"`
		} `json:"Directory"`
	} `json:"MediaContainer"`
}

// GetLibraries calls GET /library/sections and returns the server's
// movie/show libraries that have a real metadata agent configured (i.e.
// not a personal-video library using "com.plexapp.agents.none"), matching
// Seerr's own syncLibraries filter.
func (c *Client) GetLibraries(ctx context.Context) ([]Library, error) {
	req, err := c.newRequest(ctx, "/library/sections")
	if err != nil {
		return nil, err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling plex server: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("plex server returned %d", resp.StatusCode)
	}

	var body librariesResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("decoding plex server response: %w", err)
	}

	libraries := make([]Library, 0, len(body.MediaContainer.Directory))
	for _, d := range body.MediaContainer.Directory {
		if d.Type != "movie" && d.Type != "show" {
			continue
		}
		if d.Agent == "com.plexapp.agents.none" {
			continue
		}
		libraries = append(libraries, Library{ID: d.Key, Name: d.Title, Type: d.Type})
	}
	return libraries, nil
}
