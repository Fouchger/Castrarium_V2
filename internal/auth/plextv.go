// Ported from Seerr's server/api/plextv.ts getUser() (MIT): looks up the
// Plex.tv account behind an auth token. Only the fields Phase 2's login
// flow needs; devices/servers/friends lookups aren't ported (they belong
// to Settings > Media Servers, issue #29/#30).
package auth

import (
	"encoding/json"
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
