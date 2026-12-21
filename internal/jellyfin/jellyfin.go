// Package jellyfin is the small slice of a Jellyfin/Emby client that user
// sign-in and import need: authenticate a user by name and password, and
// list a server's users. Ported from the corresponding calls in Seerr's
// server/api/jellyfin.ts (MIT): same AuthenticateByName request, same
// X-Emby-Authorization header, same /Users listing. The fuller media-server
// client (status, libraries, library sync) is tracked in #223.
package jellyfin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const requestTimeout = 10 * time.Second

// ErrInvalidCredentials is returned when the server rejects the login.
var ErrInvalidCredentials = errors.New("invalid jellyfin credentials")

// User is the subset of a Jellyfin/Emby user Castrarium stores.
type User struct {
	ID            string
	Name          string
	IsAdmin       bool
	PrimaryImage  string
	AccessToken   string // only set by Authenticate
	ServerName    string // only set by Authenticate
	ServerVersion string
}

type Client struct {
	baseURL  string
	apiKey   string
	deviceID string
	http     *http.Client
}

// New returns a client for the server at rawURL (e.g. http://jellyfin:8096).
// apiKey is only needed for ListUsers.
func New(rawURL, apiKey, deviceID string) (*Client, error) {
	u, err := url.Parse(strings.TrimRight(rawURL, "/"))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("invalid media server URL %q", rawURL)
	}
	return &Client{baseURL: u.String(), apiKey: apiKey, deviceID: deviceID, http: &http.Client{Timeout: requestTimeout}}, nil
}

func (c *Client) authHeader() string {
	return fmt.Sprintf(`MediaBrowser Client="Castrarium", Device="Castrarium", DeviceId=%q, Version="1.0"`, c.deviceID)
}

type authResponse struct {
	User struct {
		ID     string `json:"Id"`
		Name   string `json:"Name"`
		Policy struct {
			IsAdministrator bool `json:"IsAdministrator"`
		} `json:"Policy"`
		PrimaryImageTag string `json:"PrimaryImageTag"`
	} `json:"User"`
	AccessToken string `json:"AccessToken"`
}

// Authenticate logs a user in with a username and password.
func (c *Client) Authenticate(ctx context.Context, username, password string) (*User, error) {
	body, _ := json.Marshal(map[string]string{"Username": username, "Pw": password})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/Users/AuthenticateByName", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Emby-Authorization", c.authHeader())

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling media server: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusBadRequest:
		return nil, ErrInvalidCredentials
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("media server returned %d", resp.StatusCode)
	}

	var out authResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("decoding media server response: %w", err)
	}
	if out.User.ID == "" {
		return nil, ErrInvalidCredentials
	}
	u := &User{ID: out.User.ID, Name: out.User.Name, IsAdmin: out.User.Policy.IsAdministrator, AccessToken: out.AccessToken}
	if out.User.PrimaryImageTag != "" {
		u.PrimaryImage = fmt.Sprintf("%s/Users/%s/Images/Primary?tag=%s", c.baseURL, out.User.ID, url.QueryEscape(out.User.PrimaryImageTag))
	}
	return u, nil
}

// ListUsers returns every user on the server (needs the admin API key).
func (c *Client) ListUsers(ctx context.Context) ([]User, error) {
	if c.apiKey == "" {
		return nil, errors.New("no media server API key configured")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/Users", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Emby-Authorization", c.authHeader())
	req.Header.Set("X-Emby-Token", c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling media server: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("media server returned %d", resp.StatusCode)
	}

	var raw []struct {
		ID     string `json:"Id"`
		Name   string `json:"Name"`
		Policy struct {
			IsAdministrator bool `json:"IsAdministrator"`
		} `json:"Policy"`
		PrimaryImageTag string `json:"PrimaryImageTag"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decoding media server response: %w", err)
	}
	users := make([]User, 0, len(raw))
	for _, r := range raw {
		u := User{ID: r.ID, Name: r.Name, IsAdmin: r.Policy.IsAdministrator}
		if r.PrimaryImageTag != "" {
			u.PrimaryImage = fmt.Sprintf("%s/Users/%s/Images/Primary?tag=%s", c.baseURL, r.ID, url.QueryEscape(r.PrimaryImageTag))
		}
		users = append(users, u)
	}
	return users, nil
}
