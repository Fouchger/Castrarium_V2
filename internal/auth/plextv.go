// Ported from Seerr's server/api/plextv.ts getUser(), getUsers() and
// getDevices() (MIT): looks up the Plex.tv account behind an auth token,
// that account's Plex "friends" (shared-server users) for the Users
// Management import-from-Plex flow (issue #25/#26), and that account's
// owned Plex Media Server devices for Settings > Media Servers' server
// picker (issue #29/#30).
package auth

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type PlexAccount struct {
	ID       int    `json:"id"`
	UUID     string `json:"uuid"`
	Email    string `json:"email"`
	Username string `json:"username"`
	Thumb    string `json:"thumb"`
}

type plexAccountResponse struct {
	User PlexAccount `json:"user"`
}

// GetPlexAccount calls GET https://plex.tv/users/account.json with the
// given Plex auth token and returns the account it identifies.
func GetPlexAccount(authToken string) (*PlexAccount, error) {
	req, err := http.NewRequest(http.MethodGet, "https://plex.tv/users/account.json", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Plex-Token", authToken)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling plex.tv: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("plex.tv returned %d", resp.StatusCode)
	}

	var body plexAccountResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("decoding plex.tv response: %w", err)
	}

	return &body.User, nil
}

// PlexFriend is one account from GET /api/users (the Plex account's
// "friends" - other accounts with access to its shared servers).
type PlexFriend struct {
	ID       string `xml:"id,attr"`
	Title    string `xml:"title,attr"`
	Username string `xml:"username,attr"`
	Email    string `xml:"email,attr"`
	Thumb    string `xml:"thumb,attr"`
	// Servers lists the servers shared with this friend (by machine id).
	Servers []struct {
		MachineIdentifier string `xml:"machineIdentifier,attr"`
	} `xml:"Server"`
}

type plexUsersResponse struct {
	Users []PlexFriend `xml:"User"`
}

// GetFriends calls GET https://plex.tv/api/users with the given Plex auth
// token and returns the accounts it lists.
func GetFriends(authToken string) ([]PlexFriend, error) {
	req, err := http.NewRequest(http.MethodGet, "https://plex.tv/api/users", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Plex-Token", authToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling plex.tv: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("plex.tv returned %d", resp.StatusCode)
	}

	var body plexUsersResponse
	if err := xml.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("decoding plex.tv response: %w", err)
	}

	return body.Users, nil
}

// PlexConnection is one way to reach a PlexDevice - a device can have
// several (local address, public address, Plex Relay, etc).
type PlexConnection struct {
	Protocol string `xml:"protocol,attr"`
	Address  string `xml:"address,attr"`
	Port     int    `xml:"port,attr"`
	Local    bool   `xml:"local,attr"`
	// URI is Plex's full connection URL, e.g.
	// "https://192-168-0-30.<hash>.plex.direct:32400" for a secure
	// connection. Plex Media Server's TLS certificate is issued for that
	// plex.direct hostname, not the bare IP in Address - connecting to
	// Address over https fails certificate verification. Host() returns
	// the right one to actually dial.
	URI string `xml:"uri,attr"`
}

// Host returns the hostname to actually connect to: the plex.direct
// hostname from URI for a secure connection (so TLS certificate
// verification succeeds), or the bare Address otherwise.
func (c PlexConnection) Host() string {
	if c.Protocol == "https" && c.URI != "" {
		if u, err := url.Parse(c.URI); err == nil && u.Hostname() != "" {
			return u.Hostname()
		}
	}
	return c.Address
}

// PlexDevice is one device/server from GET /api/resources - filtered by
// GetDevices to those that provide "server" and are owned by the account
// behind the auth token.
type PlexDevice struct {
	Name             string           `xml:"name,attr"`
	Product          string           `xml:"product,attr"`
	ClientIdentifier string           `xml:"clientIdentifier,attr"`
	Provides         string           `xml:"provides,attr"`
	Owned            boolAttr         `xml:"owned,attr"`
	Connections      []PlexConnection `xml:"Connection"`
}

// ProvidesServer reports whether this device advertises the "server"
// capability (as opposed to e.g. "client" or "player").
func (d PlexDevice) ProvidesServer() bool {
	for _, p := range strings.Split(d.Provides, ",") {
		if p == "server" {
			return true
		}
	}
	return false
}

// boolAttr decodes Plex's "0"/"1" XML attribute convention as a bool.
type boolAttr bool

func (b *boolAttr) UnmarshalXMLAttr(attr xml.Attr) error {
	*b = attr.Value == "1"
	return nil
}

type plexResourcesResponse struct {
	Devices []PlexDevice `xml:"Device"`
}

// GetDevices calls GET https://plex.tv/api/resources?includeHttps=1 with
// the given Plex auth token and returns the account's owned devices that
// provide the "server" capability (i.e. Plex Media Servers it owns), each
// with its possible connections (address/port/protocol) for Settings >
// Media Servers' server picker.
func GetDevices(authToken string) ([]PlexDevice, error) {
	req, err := http.NewRequest(http.MethodGet, "https://plex.tv/api/resources?includeHttps=1", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Plex-Token", authToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling plex.tv: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("plex.tv returned %d", resp.StatusCode)
	}

	var body plexResourcesResponse
	if err := xml.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("decoding plex.tv response: %w", err)
	}

	devices := make([]PlexDevice, 0, len(body.Devices))
	for _, d := range body.Devices {
		if d.ProvidesServer() && bool(d.Owned) {
			devices = append(devices, d)
		}
	}
	return devices, nil
}

// HasServerAccess reports whether this friend has been shared the Plex
// server with the given machine identifier.
func (f PlexFriend) HasServerAccess(machineID string) bool {
	if machineID == "" {
		return false
	}
	for _, s := range f.Servers {
		if s.MachineIdentifier == machineID {
			return true
		}
	}
	return false
}
