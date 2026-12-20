// Settings > Notifications > Email - real OAuth2 ("Modern Auth") support
// for Outlook.com/Office 365's SMTP (issue #232). There is no Seerr
// equivalent to port from - Seerr's own Email agent is basic-auth-only
// too (see THIRD_PARTY_LICENSES/seerr/NOTICE.md's entry for this file).
//
// Scope: Microsoft only. Outlook.com and Office 365/Microsoft 365 share
// the same login.microsoftonline.com endpoints, so one flow covers both.
// Gmail/Google Workspace OAuth2 is explicitly OUT of scope for this pass
// (Google uses different endpoints/consent flow entirely) and isn't
// touched anywhere in this file - a future separate issue, not an
// oversight.
//
// Public-client Authorization Code + PKCE (RFC 7636) flow, not a client
// secret: Castrarium can't ship one shared Azure AD app registration the
// way a traditional web app might, because Azure AD requires an exact
// registered redirect URI and every Castrarium instance is a different
// deployment at a different URL - the same "bring your own credentials"
// reasoning as the existing TMDB API key (see this NOTICE's appInfo.ts
// entry). So each instance's admin registers their own Azure AD app as a
// "public client" (Microsoft's own documented configuration for mobile/
// desktop apps) and pastes its Application (client) ID into Settings >
// Notifications > Email - no client secret exists for Castrarium to
// store or for the admin to protect.
package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/smtp"
	"net/url"
	"strings"
	"sync"
	"time"
)

// microsoftOAuthScope requests the SMTP.Send delegated permission plus
// offline_access (for the refresh token) and the openid/profile/email
// claims the id_token needs to carry preferred_username/email.
const microsoftOAuthScope = "offline_access openid profile email https://outlook.office.com/SMTP.Send"

const (
	microsoftAuthorizeURLFmt = "https://login.microsoftonline.com/%s/oauth2/v2.0/authorize"
	microsoftTokenURLFmt     = "https://login.microsoftonline.com/%s/oauth2/v2.0/token"
)

// pkceEntryTTL bounds how long a /start redirect's PKCE code_verifier is
// held in memory waiting for the matching /callback - long enough for an
// admin to actually sign in at Microsoft, short enough that an abandoned
// attempt doesn't linger forever.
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
// the api role serves these callbacks. One instance per provider (see
// Server.microsoftOAuth/googleOAuth) - renamed from microsoftOAuthState
// when Google OAuth2 (#235) was added, since the type itself was never
// Microsoft-specific.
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
// Host from a reverse proxy when present - no such helper already exists
// elsewhere in internal/api, so this builds it straight from net/http's
// request fields. Defaults to https unless the request itself arrived
// over plain http: Azure AD only requires the redirect_uri to exactly
// match what's registered on the app, not that it be served over TLS -
// the admin must register the exact URL their instance is actually
// reachable at (documented in the frontend's help text, see
// EmailTab.tsx).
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

func microsoftRedirectURI(r *http.Request) string {
	return requestBaseURL(r) + "/api/v1/settings/notifications/email/oauth/microsoft/callback"
}

func microsoftTenantOrDefault(cfg map[string]any) string {
	if t := strField(cfg, "oauthTenant"); t != "" {
		return t
	}
	return "common"
}

// handleMicrosoftOAuthStart reads the already-saved Email config's
// oauthClientId/oauthTenant (not whatever's currently typed into the
// form but unsaved - the frontend disables the Connect button until
// those match, see EmailTab.tsx), generates a PKCE verifier/challenge and
// a random state, stashes the verifier server-side, and redirects the
// browser to Microsoft's authorize endpoint.
func (s *Server) handleMicrosoftOAuthStart(w http.ResponseWriter, r *http.Request) {
	cfgRaw, err := s.settings.GetNotificationAgent(r.Context(), "email")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load Email settings.")
		return
	}
	var cfg map[string]any
	_ = json.Unmarshal(cfgRaw, &cfg)

	clientID := strField(cfg, "oauthClientId")
	if clientID == "" {
		writeError(w, http.StatusBadRequest, "Save the Microsoft OAuth Client ID first.")
		return
	}
	tenant := microsoftTenantOrDefault(cfg)

	verifier, err := randomURLSafeString(64)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to start Microsoft sign-in.")
		return
	}
	state, err := randomURLSafeString(32)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to start Microsoft sign-in.")
		return
	}
	s.microsoftOAuth.put(state, verifier)

	params := url.Values{}
	params.Set("client_id", clientID)
	params.Set("response_type", "code")
	params.Set("redirect_uri", microsoftRedirectURI(r))
	params.Set("response_mode", "query")
	params.Set("scope", microsoftOAuthScope)
	params.Set("state", state)
	params.Set("code_challenge", pkceChallenge(verifier))
	params.Set("code_challenge_method", "S256")

	authorizeURL := fmt.Sprintf(microsoftAuthorizeURLFmt, url.PathEscape(tenant)) + "?" + params.Encode()
	http.Redirect(w, r, authorizeURL, http.StatusFound)
}

// microsoftTokenResponse covers both the authorization_code and
// refresh_token grant responses from Microsoft's /token endpoint, plus
// its error shape (error/error_description) for a failed exchange.
type microsoftTokenResponse struct {
	AccessToken      string `json:"access_token"`
	RefreshToken     string `json:"refresh_token"`
	ExpiresIn        int    `json:"expires_in"`
	IDToken          string `json:"id_token"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

func exchangeMicrosoftToken(ctx context.Context, tenant string, form url.Values) (*microsoftTokenResponse, error) {
	endpoint := fmt.Sprintf(microsoftTokenURLFmt, url.PathEscape(tenant))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: notificationTestTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("unable to reach Microsoft's token endpoint: %w", err)
	}
	defer resp.Body.Close()

	var tok microsoftTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil {
		return nil, fmt.Errorf("unexpected response from Microsoft's token endpoint: %w", err)
	}
	if tok.Error != "" {
		msg := tok.ErrorDescription
		if msg == "" {
			msg = tok.Error
		}
		return nil, fmt.Errorf("%s", msg)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("Microsoft's token endpoint returned HTTP %d", resp.StatusCode)
	}
	return &tok, nil
}

// microsoftAccountFromIDToken pulls preferred_username (falling back to
// email) out of the id_token JWT's payload segment. No signature
// verification is performed - this token came directly from Microsoft's
// own token endpoint over TLS in the same request that just handed us
// the access/refresh tokens, not from an untrusted third party, so there
// is nothing a signature check would protect against here.
func microsoftAccountFromIDToken(idToken string) string {
	parts := strings.Split(idToken, ".")
	if len(parts) < 2 {
		return ""
	}
	payload := parts[1]
	if rem := len(payload) % 4; rem != 0 {
		payload += strings.Repeat("=", 4-rem)
	}
	raw, err := base64.URLEncoding.DecodeString(payload)
	if err != nil {
		return ""
	}
	var claims struct {
		PreferredUsername string `json:"preferred_username"`
		Email             string `json:"email"`
	}
	if err := json.Unmarshal(raw, &claims); err != nil {
		return ""
	}
	if claims.PreferredUsername != "" {
		return claims.PreferredUsername
	}
	return claims.Email
}

// handleMicrosoftOAuthCallback is Microsoft's redirect target - a plain
// top-level browser navigation from login.microsoftonline.com, which
// can't carry a custom header, only whatever cookies the browser sends
// along. It is deliberately NOT mounted behind requirePermission (or even
// requireUser): knowledge of the single-use `state` value (randomly
// generated server-side and handed out only via the admin-gated /start
// redirect) stands in for that proof here, the same trust model as the
// authorization `code` itself - this mirrors how Microsoft's own redirect
// is itself unauthenticated from Castrarium's point of view. On any
// error it renders a small self-contained HTML page explaining what went
// wrong in plain English, since a human is looking at this page in a
// popup - never a bare JSON error or a 500.
func (s *Server) handleMicrosoftOAuthCallback(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	if errCode := q.Get("error"); errCode != "" {
		desc := q.Get("error_description")
		if desc == "" {
			desc = errCode
		}
		writeOAuthErrorPage(w, "Microsoft", "Microsoft sign-in failed: "+desc)
		return
	}

	state := q.Get("state")
	code := q.Get("code")
	if state == "" || code == "" {
		writeOAuthErrorPage(w, "Microsoft", "Missing sign-in information from Microsoft. Please try connecting your Microsoft account again.")
		return
	}

	verifier, ok := s.microsoftOAuth.take(state)
	if !ok {
		writeOAuthErrorPage(w, "Microsoft", "This sign-in attempt has expired or was already used. Please try connecting your Microsoft account again.")
		return
	}

	ctx := r.Context()
	cfgRaw, err := s.settings.GetNotificationAgent(ctx, "email")
	if err != nil {
		writeOAuthErrorPage(w, "Microsoft", "Unable to load Email settings.")
		return
	}
	var cfg map[string]any
	_ = json.Unmarshal(cfgRaw, &cfg)
	if cfg == nil {
		cfg = map[string]any{}
	}

	clientID := strField(cfg, "oauthClientId")
	if clientID == "" {
		writeOAuthErrorPage(w, "Microsoft", "The Microsoft OAuth Client ID was cleared before sign-in finished. Save the Client ID and try again.")
		return
	}
	tenant := microsoftTenantOrDefault(cfg)

	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("client_id", clientID)
	form.Set("code", code)
	form.Set("redirect_uri", microsoftRedirectURI(r))
	form.Set("code_verifier", verifier)
	form.Set("scope", microsoftOAuthScope)

	tok, err := exchangeMicrosoftToken(ctx, tenant, form)
	if err != nil {
		writeOAuthErrorPage(w, "Microsoft", "Microsoft sign-in failed: "+err.Error())
		return
	}

	account := microsoftAccountFromIDToken(tok.IDToken)

	cfg["oauthRefreshToken"] = tok.RefreshToken
	cfg["oauthAccessToken"] = tok.AccessToken
	cfg["oauthAccessTokenExpiresAt"] = time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second).Format(time.RFC3339)
	cfg["oauthAccount"] = account

	raw, err := json.Marshal(cfg)
	if err != nil {
		writeOAuthErrorPage(w, "Microsoft", "Unable to save the connected Microsoft account.")
		return
	}
	if err := s.settings.SetNotificationAgent(ctx, "email", raw); err != nil {
		writeOAuthErrorPage(w, "Microsoft", "Unable to save the connected Microsoft account.")
		return
	}

	writeOAuthSuccessPage(w, "Microsoft", "microsoft")
}

// handleMicrosoftOAuthDisconnect clears the connected account's tokens
// from the Email agent's saved config, leaving oauthClientId/oauthTenant
// alone so reconnecting doesn't require re-entering them.
func (s *Server) handleMicrosoftOAuthDisconnect(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	cfgRaw, err := s.settings.GetNotificationAgent(ctx, "email")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load Email settings.")
		return
	}
	var cfg map[string]any
	_ = json.Unmarshal(cfgRaw, &cfg)
	if cfg == nil {
		cfg = map[string]any{}
	}

	delete(cfg, "oauthRefreshToken")
	delete(cfg, "oauthAccessToken")
	delete(cfg, "oauthAccessTokenExpiresAt")
	delete(cfg, "oauthAccount")

	raw, err := json.Marshal(cfg)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to disconnect the Microsoft account.")
		return
	}
	if err := s.settings.SetNotificationAgent(ctx, "email", raw); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to disconnect the Microsoft account.")
		return
	}
	writeRawJSON(w, http.StatusOK, raw)
}

// writeOAuthErrorPage and writeOAuthSuccessPage are shared by every OAuth2
// provider's callback (Microsoft, Google - #235) - providerLabel is the
// human-facing name ("Microsoft"/"Google") and providerKey is the
// postMessage discriminator microsoftOAuth.ts/googleOAuth.ts listen for.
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
// via microsoftOAuth.ts/googleOAuth.ts) that the connect flow finished,
// then closes itself. Falls back to plain text if there's no opener - e.g.
// the admin navigated here directly rather than through the popup flow.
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

// xoauth2Auth implements net/smtp's Auth interface for the XOAUTH2 SASL
// mechanism, which the standard library does not provide. Per the
// mechanism's spec, Start's returned bytes are the literal
// "user=<email>\x01auth=Bearer <token>\x01\x01" initial response -
// net/smtp's Client.Auth base64-encodes whatever Start/Next return before
// writing it to the wire (same as the stdlib's own PlainAuth), so this
// type must NOT base64-encode it itself.
type xoauth2Auth struct {
	username    string
	accessToken string
}

func (a *xoauth2Auth) Start(_ *smtp.ServerInfo) (string, []byte, error) {
	resp := []byte("user=" + a.username + "\x01auth=Bearer " + a.accessToken + "\x01\x01")
	return "XOAUTH2", resp, nil
}

// Next is only ever called with more=true in practice: a successful
// XOAUTH2 exchange ends in a 235 response with no further challenge, so
// Next never runs; a failed one gets a 334 continuation carrying a
// base64 JSON error blob that the server expects an empty response to,
// to complete the (failing) handshake gracefully - after which the
// resulting SMTP error propagates normally through Client.Auth.
func (a *xoauth2Auth) Next(_ []byte, more bool) ([]byte, error) {
	if more {
		return nil, nil
	}
	return nil, nil
}

// ensureEmailOAuthAccessToken refreshes cfg's cached Microsoft access
// token (mutating cfg in place) if it's missing or within 60 seconds of
// expiring, so a test-send (or any future real send) doesn't always pay
// for a token-endpoint round trip. The refreshed token(s) are persisted
// back into the Email agent's actually-SAVED config via a read-modify-
// write (not the possibly-unsaved cfg the caller passed in, which may be
// the request body's in-form values) - same merge pattern as every other
// mutation in this file. Microsoft sometimes rotates the refresh token on
// use, so that's persisted too.
func (s *Server) ensureEmailOAuthAccessToken(ctx context.Context, cfg map[string]any) error {
	refreshToken := strField(cfg, "oauthRefreshToken")
	if refreshToken == "" {
		return fmt.Errorf("Microsoft sign-in has expired or been revoked - reconnect your account")
	}

	if accessToken := strField(cfg, "oauthAccessToken"); accessToken != "" {
		if expiresAt, err := time.Parse(time.RFC3339, strField(cfg, "oauthAccessTokenExpiresAt")); err == nil {
			if time.Now().Add(60 * time.Second).Before(expiresAt) {
				return nil
			}
		}
	}

	clientID := strField(cfg, "oauthClientId")
	if clientID == "" {
		return fmt.Errorf("Microsoft sign-in has expired or been revoked - reconnect your account")
	}
	tenant := microsoftTenantOrDefault(cfg)

	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("client_id", clientID)
	form.Set("refresh_token", refreshToken)
	form.Set("scope", microsoftOAuthScope)

	tok, err := exchangeMicrosoftToken(ctx, tenant, form)
	if err != nil {
		return fmt.Errorf("Microsoft sign-in has expired or been revoked - reconnect your account (%w)", err)
	}

	newAccessToken := tok.AccessToken
	newExpiresAt := time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second).Format(time.RFC3339)
	newRefreshToken := refreshToken
	if tok.RefreshToken != "" {
		newRefreshToken = tok.RefreshToken
	}

	cfg["oauthAccessToken"] = newAccessToken
	cfg["oauthAccessTokenExpiresAt"] = newExpiresAt
	cfg["oauthRefreshToken"] = newRefreshToken

	if savedRaw, err := s.settings.GetNotificationAgent(ctx, "email"); err == nil {
		var saved map[string]any
		if json.Unmarshal(savedRaw, &saved) == nil && saved != nil {
			saved["oauthAccessToken"] = newAccessToken
			saved["oauthAccessTokenExpiresAt"] = newExpiresAt
			saved["oauthRefreshToken"] = newRefreshToken
			if raw, err := json.Marshal(saved); err == nil {
				_ = s.settings.SetNotificationAgent(ctx, "email", raw)
			}
		}
	}

	return nil
}
