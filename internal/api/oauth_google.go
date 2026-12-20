// Settings > Notifications > Email - real OAuth2 support for Gmail/Google
// Workspace's SMTP (issue #235), alongside oauth_microsoft.go's Microsoft
// flow (#232). There is no Seerr equivalent to port from - Seerr's own
// Email agent is basic-auth-only too (see this file's entry in
// THIRD_PARTY_LICENSES/seerr/NOTICE.md).
//
// Unlike Microsoft, Google's OAuth2 implementation requires a client
// secret even when using PKCE, for both its "Web application" and
// "Desktop app" client types - confirmed against Google's own developer
// documentation and community reports before writing this (not assumed):
// Google's desktop-app guide describes desktop apps as public clients that
// "cannot keep secrets confidential" and says to always use PKCE, but
// still requires a client_secret value in the token exchange request (it's
// just not treated as sensitive). So, unlike the Microsoft flow, the admin
// must paste BOTH a Client ID and a Client Secret here - still "bring your
// own credentials" (each instance registers its own Google Cloud OAuth
// client), just two fields instead of one; Google does not offer a true
// secretless public-client flow the way Microsoft does. Use a "Web
// application" client type (not "Desktop app", which restricts the
// redirect URI to localhost/127.0.0.1 - no use for a real deployed
// instance) with this server's own callback URL added to its authorized
// redirect URIs.
//
// Scope requested: https://mail.google.com/ (Google's own documented scope
// for IMAP/POP/SMTP access - https://developers.google.com/gmail/xoauth_migration)
// plus openid/email for the id_token's email claim. access_type=offline
// and prompt=consent are both required to reliably get a refresh_token
// back - Google only returns one on a user's first consent to a given
// client unless prompt=consent forces the consent screen again.
package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const googleOAuthScope = "https://mail.google.com/ openid email"

const (
	googleAuthorizeURL = "https://accounts.google.com/o/oauth2/v2/auth"
	googleTokenURL     = "https://oauth2.googleapis.com/token"
)

func googleRedirectURI(r *http.Request) string {
	return requestBaseURL(r) + "/api/v1/settings/notifications/email/oauth/google/callback"
}

// handleGoogleOAuthStart mirrors handleMicrosoftOAuthStart - see its
// comment for the shared reasoning (reads the saved config, not the
// in-form value; PKCE verifier/state generation). Google additionally
// needs a saved Client Secret before starting, since its token endpoint
// requires one even with PKCE (see this file's header comment).
func (s *Server) handleGoogleOAuthStart(w http.ResponseWriter, r *http.Request) {
	cfgRaw, err := s.settings.GetNotificationAgent(r.Context(), "email")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load Email settings.")
		return
	}
	var cfg map[string]any
	_ = json.Unmarshal(cfgRaw, &cfg)

	clientID := strField(cfg, "oauthClientId")
	clientSecret := strField(cfg, "oauthClientSecret")
	if clientID == "" || clientSecret == "" {
		writeError(w, http.StatusBadRequest, "Save the Google OAuth Client ID and Client Secret first.")
		return
	}

	verifier, err := randomURLSafeString(64)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to start Google sign-in.")
		return
	}
	state, err := randomURLSafeString(32)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to start Google sign-in.")
		return
	}
	s.googleOAuth.put(state, verifier)

	params := url.Values{}
	params.Set("client_id", clientID)
	params.Set("response_type", "code")
	params.Set("redirect_uri", googleRedirectURI(r))
	params.Set("scope", googleOAuthScope)
	params.Set("state", state)
	params.Set("code_challenge", pkceChallenge(verifier))
	params.Set("code_challenge_method", "S256")
	params.Set("access_type", "offline")
	params.Set("prompt", "consent")

	http.Redirect(w, r, googleAuthorizeURL+"?"+params.Encode(), http.StatusFound)
}

// googleTokenResponse covers both the authorization_code and refresh_token
// grant responses from Google's /token endpoint, plus its error shape.
type googleTokenResponse struct {
	AccessToken      string `json:"access_token"`
	RefreshToken     string `json:"refresh_token"`
	ExpiresIn        int    `json:"expires_in"`
	IDToken          string `json:"id_token"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

func exchangeGoogleToken(ctx context.Context, form url.Values) (*googleTokenResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, googleTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: notificationTestTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("unable to reach Google's token endpoint: %w", err)
	}
	defer resp.Body.Close()

	var tok googleTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil {
		return nil, fmt.Errorf("unexpected response from Google's token endpoint: %w", err)
	}
	if tok.Error != "" {
		msg := tok.ErrorDescription
		if msg == "" {
			msg = tok.Error
		}
		return nil, fmt.Errorf("%s", msg)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("Google's token endpoint returned HTTP %d", resp.StatusCode)
	}
	return &tok, nil
}

// googleAccountFromIDToken pulls the email claim out of the id_token JWT's
// payload segment - same no-signature-verification reasoning as
// microsoftAccountFromIDToken (this token came directly from Google's own
// token endpoint over TLS, not from an untrusted third party).
func googleAccountFromIDToken(idToken string) string {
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
		Email string `json:"email"`
	}
	if err := json.Unmarshal(raw, &claims); err != nil {
		return ""
	}
	return claims.Email
}

// handleGoogleOAuthCallback mirrors handleMicrosoftOAuthCallback - see its
// comment for why it's deliberately unauthenticated. The only structural
// difference is that Google's token exchange also needs client_secret.
func (s *Server) handleGoogleOAuthCallback(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	if errCode := q.Get("error"); errCode != "" {
		writeOAuthErrorPage(w, "Google", "Google sign-in failed: "+errCode)
		return
	}

	state := q.Get("state")
	code := q.Get("code")
	if state == "" || code == "" {
		writeOAuthErrorPage(w, "Google", "Missing sign-in information from Google. Please try connecting your Google account again.")
		return
	}

	verifier, ok := s.googleOAuth.take(state)
	if !ok {
		writeOAuthErrorPage(w, "Google", "This sign-in attempt has expired or was already used. Please try connecting your Google account again.")
		return
	}

	ctx := r.Context()
	cfgRaw, err := s.settings.GetNotificationAgent(ctx, "email")
	if err != nil {
		writeOAuthErrorPage(w, "Google", "Unable to load Email settings.")
		return
	}
	var cfg map[string]any
	_ = json.Unmarshal(cfgRaw, &cfg)
	if cfg == nil {
		cfg = map[string]any{}
	}

	clientID := strField(cfg, "oauthClientId")
	clientSecret := strField(cfg, "oauthClientSecret")
	if clientID == "" || clientSecret == "" {
		writeOAuthErrorPage(w, "Google", "The Google OAuth Client ID/Secret were cleared before sign-in finished. Save them and try again.")
		return
	}

	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)
	form.Set("code", code)
	form.Set("redirect_uri", googleRedirectURI(r))
	form.Set("code_verifier", verifier)

	tok, err := exchangeGoogleToken(ctx, form)
	if err != nil {
		writeOAuthErrorPage(w, "Google", "Google sign-in failed: "+err.Error())
		return
	}

	account := googleAccountFromIDToken(tok.IDToken)

	cfg["oauthRefreshToken"] = tok.RefreshToken
	cfg["oauthAccessToken"] = tok.AccessToken
	cfg["oauthAccessTokenExpiresAt"] = time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second).Format(time.RFC3339)
	cfg["oauthAccount"] = account

	raw, err := json.Marshal(cfg)
	if err != nil {
		writeOAuthErrorPage(w, "Google", "Unable to save the connected Google account.")
		return
	}
	if err := s.settings.SetNotificationAgent(ctx, "email", raw); err != nil {
		writeOAuthErrorPage(w, "Google", "Unable to save the connected Google account.")
		return
	}

	writeOAuthSuccessPage(w, "Google", "google")
}

// handleGoogleOAuthDisconnect mirrors handleMicrosoftOAuthDisconnect -
// clears the connected account's tokens, keeps oauthClientId/
// oauthClientSecret so reconnecting doesn't require re-entering them.
func (s *Server) handleGoogleOAuthDisconnect(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusInternalServerError, "Unable to disconnect the Google account.")
		return
	}
	if err := s.settings.SetNotificationAgent(ctx, "email", raw); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to disconnect the Google account.")
		return
	}
	writeRawJSON(w, http.StatusOK, raw)
}

// ensureEmailGoogleAccessToken mirrors ensureEmailOAuthAccessToken (see its
// comment) for Google's token endpoint, which additionally requires
// client_secret on the refresh grant too.
func (s *Server) ensureEmailGoogleAccessToken(ctx context.Context, cfg map[string]any) error {
	refreshToken := strField(cfg, "oauthRefreshToken")
	if refreshToken == "" {
		return fmt.Errorf("Google sign-in has expired or been revoked - reconnect your account")
	}

	if accessToken := strField(cfg, "oauthAccessToken"); accessToken != "" {
		if expiresAt, err := time.Parse(time.RFC3339, strField(cfg, "oauthAccessTokenExpiresAt")); err == nil {
			if time.Now().Add(60 * time.Second).Before(expiresAt) {
				return nil
			}
		}
	}

	clientID := strField(cfg, "oauthClientId")
	clientSecret := strField(cfg, "oauthClientSecret")
	if clientID == "" || clientSecret == "" {
		return fmt.Errorf("Google sign-in has expired or been revoked - reconnect your account")
	}

	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)
	form.Set("refresh_token", refreshToken)

	tok, err := exchangeGoogleToken(ctx, form)
	if err != nil {
		return fmt.Errorf("Google sign-in has expired or been revoked - reconnect your account (%w)", err)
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
