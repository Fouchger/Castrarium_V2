// Helpers shared by Castrarium's OAuth2 Email agent connect flows. Google's
// flow (oauth_google.go, issue #235) uses the Authorization Code + PKCE
// (RFC 7636) redirect flow, so it needs the PKCE state store, challenge
// computation, and the shared HTML result pages. Microsoft's flow
// (oauth_microsoft.go, issue #232/#237) moved to the device code flow
// (RFC 8628), which needs none of this - no redirect URI, no PKCE, no
// browser-rendered result page, just a code shown in the UI and a polling
// loop - so these helpers live here now rather than in oauth_microsoft.go,
// where they originated before the #237 redesign.
package api

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"html"
	"net/http"
	"sync"
	"time"
)

// pkceEntryTTL bounds how long a /start redirect's PKCE code_verifier is
// held in memory waiting for the matching /callback - long enough for an
// admin to actually sign in at the provider, short enough that an
// abandoned attempt doesn't linger forever.
const pkceEntryTTL = 10 * time.Minute

type pkceEntry struct {
	codeVerifier string
	createdAt    time.Time
}

// oauthPKCEState is a process-local map of in-flight PKCE code_verifiers
// keyed by the `state` value handed to the provider - a sync.Mutex-guarded
// map is enough here (unlike auth.SessionStore, which is Redis-backed):
// entries are single-use, live for one browser round-trip, and don't need
// to survive a restart or be visible to other worker processes, since only
// the api role serves these callbacks.
type oauthPKCEState struct {
	mu      sync.Mutex
	entries map[string]pkceEntry
}

func newOAuthPKCEState() *oauthPKCEState {
	return &oauthPKCEState{entries: map[string]pkceEntry{}}
}

func (m *oauthPKCEState) put(state, codeVerifier string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.evictLocked()
	m.entries[state] = pkceEntry{codeVerifier: codeVerifier, createdAt: time.Now()}
}

// take returns and deletes the code_verifier for state - single-use, same
// as the authorization code itself.
func (m *oauthPKCEState) take(state string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.evictLocked()
	entry, ok := m.entries[state]
	if ok {
		delete(m.entries, state)
	}
	return entry.codeVerifier, ok
}

func (m *oauthPKCEState) evictLocked() {
	cutoff := time.Now().Add(-pkceEntryTTL)
	for k, v := range m.entries {
		if v.createdAt.Before(cutoff) {
			delete(m.entries, k)
		}
	}
}

func randomURLSafeString(byteLen int) (string, error) {
	buf := make([]byte, byteLen)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// pkceChallenge computes RFC 7636's S256 code_challenge: base64url
// (no padding) of the SHA-256 digest of the verifier.
func pkceChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// requestBaseURL figures out this server's own externally-reachable base
// URL from the incoming request, honoring X-Forwarded-Proto/X-Forwarded-
// Host from a reverse proxy when present. Defaults to https unless the
// request itself arrived over plain http: a redirect-based provider (e.g.
// Google) only requires the redirect_uri to exactly match what's
// registered on the app, not that it be served over TLS - the admin must
// register the exact URL their instance is actually reachable at.
func requestBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		scheme = proto
	}
	host := r.Host
	if h := r.Header.Get("X-Forwarded-Host"); h != "" {
		host = h
	}
	return scheme + "://" + host
}

// writeOAuthErrorPage and writeOAuthSuccessPage are rendered by a redirect-
// based provider's callback (currently Google only - Microsoft's device
// flow has no browser callback at all) - providerLabel is the human-facing
// name and providerKey is the postMessage discriminator emailOAuth.ts
// listens for.
func writeOAuthErrorPage(w http.ResponseWriter, providerLabel, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"><title>%s sign-in</title></head>
<body style="font-family: sans-serif; padding: 2rem; max-width: 32rem; margin: 0 auto; color: #1a1a1a;">
<h2>%s sign-in didn't complete</h2>
<p>%s</p>
<p>You can close this window and try again.</p>
</body>
</html>`, html.EscapeString(providerLabel), html.EscapeString(providerLabel), html.EscapeString(message))
}

// writeOAuthSuccessPage's script notifies the opener window (EmailTab.tsx,
// via emailOAuth.ts) that the connect flow finished, then closes itself.
// Falls back to plain text if there's no opener - e.g. the admin navigated
// here directly rather than through the popup flow.
func writeOAuthSuccessPage(w http.ResponseWriter, providerLabel, providerKey string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"><title>%s sign-in</title></head>
<body style="font-family: sans-serif; padding: 2rem; max-width: 32rem; margin: 0 auto; color: #1a1a1a;">
<p>%s account connected. You can close this window.</p>
<script>
  if (window.opener) {
    window.opener.postMessage({ type: 'castrarium-oauth-complete', provider: '%s' }, window.location.origin);
    window.close();
  }
</script>
</body>
</html>`, html.EscapeString(providerLabel), html.EscapeString(providerLabel), providerKey)
}
