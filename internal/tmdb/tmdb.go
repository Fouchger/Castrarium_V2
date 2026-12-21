// Package tmdb is a minimal client for The Movie Database's public API -
// just enough to port Seerr's GET /backdrops (server/routes/index.ts,
// MIT): trending movies/TV this week, their backdrop images, used for the
// Login page's background. The fuller Discover/Search integration
// (trending lists, detail pages, watchlist sync) is Phase 3 (issue #50);
// this is a deliberately small slice pulled forward just for Login.
package tmdb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

const baseURL = "https://api.themoviedb.org/3"

type Client struct {
	apiKey string
	http   *http.Client
}

// New returns a Client. apiKey may be empty; callers should treat an empty
// key as "TMDB features disabled" rather than calling the client.
func New(apiKey string) *Client {
	return &Client{apiKey: apiKey, http: http.DefaultClient}
}

// Enabled reports whether TMDB calls can be made: either this Client has
// a key from the TMDB_API_KEY env var, or overrideKey (typically the
// admin-configured Settings > General key) is non-empty.
func (c *Client) Enabled(overrideKey string) bool {
	return overrideKey != "" || c.apiKey != ""
}

// resolveKey prefers overrideKey (the admin-configured Settings > General
// key, when set) over the env var this Client was constructed with.
func (c *Client) resolveKey(overrideKey string) string {
	if overrideKey != "" {
		return overrideKey
	}
	return c.apiKey
}

type trendingResult struct {
	BackdropPath *string `json:"backdrop_path"`
	MediaType    string  `json:"media_type"`
}

type trendingResponse struct {
	Results []trendingResult `json:"results"`
}

// TrendingBackdrops returns this week's trending movies/TV's backdrop
// image paths (e.g. "/abc123.jpg" - the caller prefixes with TMDB's image
// CDN base URL), skipping any without one.
func (c *Client) TrendingBackdrops(ctx context.Context, overrideKey string) ([]string, error) {
	key := c.resolveKey(overrideKey)
	if key == "" {
		return nil, fmt.Errorf("tmdb: no API key configured")
	}

	u := fmt.Sprintf("%s/trending/all/week?%s", baseURL, url.Values{"api_key": {key}}.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling tmdb: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tmdb returned %d", resp.StatusCode)
	}

	var body trendingResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("decoding tmdb response: %w", err)
	}

	backdrops := make([]string, 0, len(body.Results))
	for _, r := range body.Results {
		if r.BackdropPath != nil && *r.BackdropPath != "" {
			backdrops = append(backdrops, *r.BackdropPath)
		}
	}

	return backdrops, nil
}
