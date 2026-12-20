// Settings > Notifications > Email - real OAuth2 ("Modern Auth") support
// for Outlook.com/Office 365's SMTP (issue #232). There is no Seerr
// equivalent to port from - Seerr's own Email agent is basic-auth-only
// too (see THIRD_PARTY_LICENSES/seerr/NOTICE.md's entry for this file).
//
// Scope: Microsoft only. Outlook.com and Office 365/Microsoft 365 share
// the same login.microsoftonline.com endpoints, so one flow covers both.
// Gmail/Google Workspace OAuth2 is a separate flow (issue #235, see
// oauth_google.go) - Google has no equivalent blocker to what drove this
// file's redesign (below), so it keeps its own per-admin-registers-an-app
// design.
//
// Device code flow (RFC 8628), not Authorization Code + PKCE - redesigned
// for issue #237 after a real user's Azure AD account (a personal
// Microsoft account with no Entra ID directory attached) hit "the ability
// to create applications outside of a directory has been deprecated" when
// trying to register their own app, exactly the earlier per-admin-
// registers-their-own-app design this file used to document and require.
// The device code flow needs NO redirect URI at all, which is exactly why
// real-world tools in this space (e.g. sasl-xoauth2, a widely-used
// Postfix/Dovecot OAuth2 relay) ship ONE shared, publicly-known multitenant
// client ID registered once by the project's own maintainers, rather than
// asking every end user to register their own app and provision a tenant
// just to get one. A device-code client ID is not a secret (same as any
// public-client ID) and is safe to commit into the open-source codebase -
// see microsoftDeviceClientID below.
package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/smtp"
	"net/url"
	"os"
	"strings"
	"time"
)

// microsoftOAuthScope requests the SMTP.Send delegated permission plus
// offline_access (for the refresh token) and the openid/profile/email
// claims the id_token needs to carry preferred_username/email.
const microsoftOAuthScope = "offline_access openid profile email https://outlook.office.com/SMTP.Send"

const (
	microsoftDeviceCodeURL = "https://login.microsoftonline.com/common/oauth2/v2.0/devicecode"
	microsoftTokenURL      = "https://login.microsoftonline.com/common/oauth2/v2.0/token"
)

// microsoftDeviceClientID is Castrarium's own shared Azure AD app
// registration's Application (client) ID - a public client with device
// code + "any organizational directory and personal Microsoft accounts"
// enabled, no redirect URI and no client secret (see this file's header
// comment for why one shared ID is correct here, unlike Google's per-admin
// design). Registered once by the project maintainer (issue #237) via the
// free Microsoft 365 Developer Program. The SMTP.Send delegated permission
// could not be pre-added under "API permissions" - this fresh tenant had
// no Office 365 Exchange Online service principal provisioned yet, and it
// isn't listed under Legacy APIs either - so Entra is expected to
// provision it and prompt for consent dynamically on first real sign-in
// instead; confirmed/adjusted once a live sign-in has actually been
// tested. Overridable via CASTRARIUM_MICROSOFT_OAUTH_CLIENT_ID for
// self-hosters who'd rather register their own multitenant app.
const microsoftDeviceClientID = "f0917653-f783-49b6-b12c-7b0f212fa886"

func microsoftClientID() string {
	if v := os.Getenv("CASTRARIUM_MICROSOFT_OAUTH_CLIENT_ID"); v != "" {
		return v
	}
	return microsoftDeviceClientID
}

// microsoftDeviceCodeResponse is Microsoft's response to starting a device
// code flow.
type microsoftDeviceCodeResponse struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
	Message         string `json:"message"`
}

// handleMicrosoftOAuthDeviceStart starts a device code flow: Castrarium's
// own shared client ID (not anything saved per-instance - there is nothing
// for the admin to register or configure here) asks Microsoft for a
// device_code/user_code pair, which the frontend shows the admin so they
// can complete sign-in at microsoft.com/devicelogin on any device.
func (s *Server) handleMicrosoftOAuthDeviceStart(w http.ResponseWriter, r *http.Request) {
	clientID := microsoftClientID()
	if clientID == "" {
		writeError(w, http.StatusServiceUnavailable, "Microsoft sign-in isn't configured on this Castrarium build yet (issue #237).")
		return
	}

	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("scope", microsoftOAuthScope)

	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, microsoftDeviceCodeURL, strings.NewReader(form.Encode()))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to start Microsoft sign-in.")
		return
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: notificationTestTimeout}
	resp, err := client.Do(req)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Unable to reach Microsoft's sign-in service.")
		return
	}
	defer resp.Body.Close()

	var dc microsoftDeviceCodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&dc); err != nil || dc.DeviceCode == "" {
		writeError(w, http.StatusBadGateway, "Unexpected response from Microsoft's sign-in service.")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"deviceCode":      dc.DeviceCode,
		"userCode":        dc.UserCode,
		"verificationUri": dc.VerificationURI,
		"expiresIn":       dc.ExpiresIn,
		"interval":        dc.Interval,
	})
}

// microsoftTokenResponse covers the device_code, authorization_code and
// refresh_token grant responses from Microsoft's /token endpoint, plus its
// error shape (error/error_description) - device-flow polling specifically
// cares about the "authorization_pending"/"slow_down" error codes, which
// mean "keep polling", not a real failure.
type microsoftTokenResponse struct {
	AccessToken      string `json:"access_token"`
	RefreshToken     string `json:"refresh_token"`
	ExpiresIn        int    `json:"expires_in"`
	IDToken          string `json:"id_token"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

func exchangeMicrosoftToken(ctx context.Context, form url.Values) (*microsoftTokenResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, microsoftTokenURL, strings.NewReader(form.Encode()))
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

// handleMicrosoftOAuthDevicePoll is called repeatedly by the frontend
// (every `interval` seconds from the /start response) with the
// device_code it was given, until the admin finishes signing in at
// microsoft.com/devicelogin or the code expires. "pending" is not an
// error - it just means keep polling; "slow_down" asks the frontend to
// increase its polling interval. Only a real failure (expired, declined)
// or success ends the loop.
func (s *Server) handleMicrosoftOAuthDevicePoll(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DeviceCode string `json:"deviceCode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.DeviceCode == "" {
		writeError(w, http.StatusBadRequest, "Missing device code.")
		return
	}

	clientID := microsoftClientID()
	if clientID == "" {
		writeError(w, http.StatusServiceUnavailable, "Microsoft sign-in isn't configured on this Castrarium build yet (issue #237).")
		return
	}

	form := url.Values{}
	form.Set("grant_type", "urn:ietf:params:oauth:grant-type:device_code")
	form.Set("client_id", clientID)
	form.Set("device_code", body.DeviceCode)

	ctx := r.Context()
	tok, err := exchangeMicrosoftToken(ctx, form)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"status": "error", "error": err.Error()})
		return
	}

	switch tok.Error {
	case "":
		// Success - fall through.
	case "authorization_pending", "slow_down":
		writeJSON(w, http.StatusOK, map[string]any{"status": "pending", "slowDown": tok.Error == "slow_down"})
		return
	case "expired_token":
		writeJSON(w, http.StatusOK, map[string]any{"status": "error", "error": "This sign-in code has expired. Please try connecting your Microsoft account again."})
		return
	case "authorization_declined":
		writeJSON(w, http.StatusOK, map[string]any{"status": "error", "error": "Sign-in was declined."})
		return
	default:
		msg := tok.ErrorDescription
		if msg == "" {
			msg = tok.Error
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": "error", "error": msg})
		return
	}

	account := microsoftAccountFromIDToken(tok.IDToken)

	cfgRaw, err := s.settings.GetNotificationAgent(ctx, "email")
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"status": "error", "error": "Unable to load Email settings."})
		return
	}
	var cfg map[string]any
	_ = json.Unmarshal(cfgRaw, &cfg)
	if cfg == nil {
		cfg = map[string]any{}
	}

	cfg["oauthRefreshToken"] = tok.RefreshToken
	cfg["oauthAccessToken"] = tok.AccessToken
	cfg["oauthAccessTokenExpiresAt"] = time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second).Format(time.RFC3339)
	cfg["oauthAccount"] = account

	raw, err := json.Marshal(cfg)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"status": "error", "error": "Unable to save the connected Microsoft account."})
		return
	}
	if err := s.settings.SetNotificationAgent(ctx, "email", raw); err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"status": "error", "error": "Unable to save the connected Microsoft account."})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"status": "connected", "account": account})
}

// handleMicrosoftOAuthDisconnect clears the connected account's tokens
// from the Email agent's saved config.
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

// xoauth2Auth implements net/smtp's Auth interface for the XOAUTH2 SASL
// mechanism, which the standard library does not provide. Per the
// mechanism's spec, Start's returned bytes are the literal
// "user=<email>\x01auth=Bearer <token>\x01\x01" initial response -
// net/smtp's Client.Auth base64-encodes whatever Start/Next return before
// writing it to the wire (same as the stdlib's own PlainAuth), so this
// type must NOT base64-encode it itself. Provider-agnostic - used by both
// Microsoft and Google (oauth_google.go), since it only needs an
// account+token.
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

	clientID := microsoftClientID()
	if clientID == "" {
		return fmt.Errorf("Microsoft sign-in has expired or been revoked - reconnect your account")
	}

	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("client_id", clientID)
	form.Set("refresh_token", refreshToken)
	form.Set("scope", microsoftOAuthScope)

	tok, err := exchangeMicrosoftToken(ctx, form)
	if err != nil || tok.Error != "" {
		msg := ""
		if tok != nil {
			msg = tok.ErrorDescription
			if msg == "" {
				msg = tok.Error
			}
		}
		if msg == "" && err != nil {
			msg = err.Error()
		}
		return fmt.Errorf("Microsoft sign-in has expired or been revoked - reconnect your account (%s)", msg)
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
