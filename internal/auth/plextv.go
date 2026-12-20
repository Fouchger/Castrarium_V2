// Ported from Seerr's server/api/plextv.ts getUser() and getUsers() (MIT):
// looks up the Plex.tv account behind an auth token, and that account's
// Plex "friends" (shared-server users) for the Users Management
// import-from-Plex flow (issue #25/#26). Devices/servers lookups aren't
// ported (they belong to Settings > Media Servers, issue #29/#30).
package auth

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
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
	defer resp.Body.Close()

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
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("plex.tv returned %d", resp.StatusCode)
	}

	var body plexUsersResponse
	if err := xml.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("decoding plex.tv response: %w", err)
	}

	return body.Users, nil
}
