// Settings > Notifications (issue #31/#32), ported from Seerr's
// server/routes/settings/notifications.ts (MIT), which mounts one GET/POST
// pair per agent (e.g. /settings/notifications/discord,
// .../discord/test). Castrarium collapses that into one generic
// GET/PUT/POST set parameterized by :agentId (see mountSettings in
// settings.go) instead of ten near-identical route pairs, since every
// agent's handler would otherwise be a copy-paste of the same four lines.
//
// Deviation (per the task's explicit instruction, not an oversight):
// Seerr's own agent config shape nests fields under enabled/embedPoster/
// types/options; Castrarium flattens every agent's fields (including
// enabled/embedPoster/types) into one object, stored opaquely as
// internal/settings' notification_agents JSONB map. This keeps the Go
// backend from needing 10 typed structs - it validates only the generic
// "is this a JSON object, and is `enabled` a bool if present" shape and
// passes the rest through untouched, the same spirit as mediaservers.go
// validating only what it must and trusting the frontend for the rest.
//
// Deviation: `types` is stored as a plain JSON integer (Seerr's own
// Notification bitmask, ported byte-for-byte - see
// web/src/pages/settings/notifications/types.ts) rather than Seerr's
// enabled/types/options nesting, but the bitmask VALUES themselves are
// identical to upstream, unlike an earlier draft of this feature that
// considered a named string-array encoding - this was corrected back to
// the real bitmask so a future real notification-dispatch engine (Phase
// 3+, out of scope here) can reuse Seerr's own hasNotificationType logic
// verbatim instead of translating between two encodings.
//
// Deviation: the webhook JSON Payload template is stored as a plain JSON
// string (no base64 step) - Seerr base64-encodes it only because of a
// legacy flat-file settings.json quirk; there's no reason to carry that
// into a Postgres JSONB column.
//
// Test-send implementations (POST .../test) are real outbound calls using
// the request body's (possibly-unsaved) config, matching Seerr's own test
// routes, which also test unsaved form values rather than persisted
// settings. Web Push's test is an honest, always-failing stub - see
// handleNotificationAgentTest - since there's no VAPID/service-worker/
// push-subscription system in this codebase yet (tracked issue linked
// from #31). Actually firing any of these agents on a real event (a
// request approved, an issue reported, etc.) is out of scope for this PR:
// Phase 3 (Search & Request) and the Issues system don't exist yet, so
// there's nothing to wire these agents to.
//
// sendEmailTest supports real OAuth2/"Modern Auth" for Outlook.com and
// Microsoft 365 as of #232 (authMethod == "oauth2", AUTH XOAUTH2 - see
// oauth_microsoft.go), alongside the original classic username/password
// SMTP AUTH PLAIN path (authMethod == "password", the default). OAuth2
// support is Microsoft-only for now; Gmail/Google Workspace still uses an
// App Password over basic auth, which works fine as-is.
package api

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/smtp"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

// notificationAgentIDs is the known set of Settings > Notifications tabs -
// GET/PUT/POST .../{agentId} 400s on anything outside this list.
var notificationAgentIDs = map[string]bool{
	"email":      true,
	"webpush":    true,
	"discord":    true,
	"gotify":     true,
	"ntfy":       true,
	"pushbullet": true,
	"pushover":   true,
	"slack":      true,
	"telegram":   true,
	"webhook":    true,
}

// notificationTestTimeout bounds every outbound test-send call - long
// enough for a slow SMTP handshake, short enough that an admin waiting on
// the Test button doesn't wait forever on an unreachable host.
const notificationTestTimeout = 8 * time.Second

func (s *Server) handleNotificationAgentsGet(w http.ResponseWriter, r *http.Request) {
	agents, err := s.settings.GetNotificationAgents(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load notification settings.")
		return
	}

	result := make(map[string]json.RawMessage, len(notificationAgentIDs))
	for id := range notificationAgentIDs {
		if cfg, ok := agents[id]; ok {
			result[id] = cfg
		} else {
			result[id] = json.RawMessage(`{}`)
		}
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleNotificationAgentGet(w http.ResponseWriter, r *http.Request) {
	agentID := chi.URLParam(r, "agentId")
	if !notificationAgentIDs[agentID] {
		writeError(w, http.StatusBadRequest, "Unknown notification agent.")
		return
	}

	cfg, err := s.settings.GetNotificationAgent(r.Context(), agentID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to load notification settings.")
		return
	}
	writeRawJSON(w, http.StatusOK, cfg)
}

// decodeAgentConfig reads the request body as a generic JSON object -
// Castrarium doesn't have 10 typed per-agent structs (see this file's
// header comment), so the only shape validated server-side is "is this an
// object, and is enabled a bool if present" (validAgentConfigShape).
func decodeAgentConfig(r *http.Request) (map[string]any, error) {
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, err
	}
	if body == nil {
		return nil, fmt.Errorf("empty body")
	}
	return body, nil
}

func validAgentConfigShape(body map[string]any) bool {
	if body == nil {
		return false
	}
	if v, ok := body["enabled"]; ok {
		if _, isBool := v.(bool); !isBool {
			return false
		}
	}
	return true
}

func (s *Server) handleNotificationAgentPut(w http.ResponseWriter, r *http.Request) {
	agentID := chi.URLParam(r, "agentId")
	if !notificationAgentIDs[agentID] {
		writeError(w, http.StatusBadRequest, "Unknown notification agent.")
		return
	}

	body, err := decodeAgentConfig(r)
	if err != nil || !validAgentConfigShape(body) {
		writeError(w, http.StatusBadRequest, "Invalid notification agent configuration.")
		return
	}

	raw, err := json.Marshal(body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid notification agent configuration.")
		return
	}

	if err := s.settings.SetNotificationAgent(r.Context(), agentID, raw); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to save notification settings.")
		return
	}
	writeRawJSON(w, http.StatusOK, raw)
}

// handleNotificationAgentTest sends a real TEST_NOTIFICATION through the
// given agent using the request body's (possibly-unsaved) config, exactly
// as Seerr's own per-agent /test routes do. `enabled` is forced true
// server-side regardless of what the form submitted - the Test button
// always attempts to send, the same semantics as Seerr's
// hasNotificationType treating TEST_NOTIFICATION as implicitly permitted.
func (s *Server) handleNotificationAgentTest(w http.ResponseWriter, r *http.Request) {
	agentID := chi.URLParam(r, "agentId")
	if !notificationAgentIDs[agentID] {
		writeError(w, http.StatusBadRequest, "Unknown notification agent.")
		return
	}

	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}

	body, err := decodeAgentConfig(r)
	if err != nil || !validAgentConfigShape(body) {
		writeError(w, http.StatusBadRequest, "Invalid notification agent configuration.")
		return
	}
	body["enabled"] = true

	ctx, cancel := context.WithTimeout(r.Context(), notificationTestTimeout)
	defer cancel()

	const testSubject = "Test Notification"
	const testMessage = "Check check, 1, 2, 3. Are we coming in clear?"

	var sendErr error
	switch agentID {
	case "discord":
		sendErr = sendDiscordTest(ctx, body, testSubject, testMessage)
	case "slack":
		sendErr = sendSlackTest(ctx, body, testSubject, testMessage)
	case "gotify":
		sendErr = sendGotifyTest(ctx, body, testSubject, testMessage)
	case "ntfy":
		sendErr = sendNtfyTest(ctx, body, testSubject, testMessage)
	case "pushbullet":
		sendErr = sendPushbulletTest(ctx, body, testSubject, testMessage)
	case "pushover":
		sendErr = sendPushoverTest(ctx, body, testSubject, testMessage)
	case "telegram":
		sendErr = sendTelegramTest(ctx, body, testSubject, testMessage)
	case "webhook":
		sendErr = sendWebhookTest(ctx, body, testSubject, testMessage)
	case "email":
		var refreshErr error
		if strField(body, "authMethod") == "oauth2" {
			if strField(body, "oauthProvider") == "google" {
				refreshErr = s.ensureEmailGoogleAccessToken(ctx, body)
			} else {
				refreshErr = s.ensureEmailOAuthAccessToken(ctx, body)
			}
		}
		if refreshErr != nil {
			sendErr = refreshErr
		} else {
			sendErr = sendEmailTest(ctx, body, testSubject, testMessage, u.Email)
		}
	case "webpush":
		sendErr = fmt.Errorf("Web Push test-send needs a VAPID keypair and a browser push subscription, neither of which exists in Castrarium yet - tracked in a separate issue linked from #31")
	default:
		sendErr = fmt.Errorf("no test sender for %s", agentID)
	}

	if sendErr != nil {
		writeJSON(w, http.StatusOK, map[string]any{"success": false, "error": sendErr.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true})
}

func writeRawJSON(w http.ResponseWriter, status int, raw json.RawMessage) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(raw)
}

// ---- generic map[string]any field helpers ----

func strField(m map[string]any, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func boolField(m map[string]any, key string) bool {
	if v, ok := m[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return false
}

func numberField(m map[string]any, key string, def float64) float64 {
	if v, ok := m[key]; ok {
		if f, ok := v.(float64); ok {
			return f
		}
	}
	return def
}

type headerPair struct{ Key, Value string }

func headerPairsField(m map[string]any, key string) []headerPair {
	var out []headerPair
	raw, ok := m[key]
	if !ok {
		return out
	}
	list, ok := raw.([]any)
	if !ok {
		return out
	}
	for _, item := range list {
		entry, ok := item.(map[string]any)
		if !ok {
			continue
		}
		k := strings.TrimSpace(strField(entry, "key"))
		v := strings.TrimSpace(strField(entry, "value"))
		if k == "" || v == "" {
			continue
		}
		out = append(out, headerPair{Key: k, Value: v})
	}
	return out
}

// ---- outbound HTTP test senders ----

func httpPostJSON(ctx context.Context, endpoint string, headers map[string]string, body any) (*http.Response, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	client := &http.Client{Timeout: notificationTestTimeout}
	return client.Do(req)
}

func checkTestResponse(resp *http.Response, err error, agentName string) error {
	if err != nil {
		return fmt.Errorf("unable to reach %s: %w", agentName, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	buf := new(bytes.Buffer)
	_, _ = io.Copy(buf, io.LimitReader(resp.Body, 2048))
	return fmt.Errorf("%s returned HTTP %d: %s", agentName, resp.StatusCode, strings.TrimSpace(buf.String()))
}

func sendDiscordTest(ctx context.Context, cfg map[string]any, subject, message string) error {
	webhookURL := strField(cfg, "webhookUrl")
	if webhookURL == "" {
		return fmt.Errorf("a Webhook URL is required")
	}

	embed := map[string]any{
		"title":       subject,
		"description": message,
		"color":       0x6741D9,
	}

	payload := map[string]any{"embeds": []any{embed}}
	if username := strField(cfg, "botUsername"); username != "" {
		payload["username"] = username
	}
	if avatar := strField(cfg, "botAvatarUrl"); avatar != "" {
		payload["avatar_url"] = avatar
	}
	if roleID := strField(cfg, "webhookRoleId"); roleID != "" && boolField(cfg, "enableMentions") {
		payload["content"] = fmt.Sprintf("<@&%s>", roleID)
	}

	resp, err := httpPostJSON(ctx, webhookURL, nil, payload)
	return checkTestResponse(resp, err, "Discord")
}

func sendSlackTest(ctx context.Context, cfg map[string]any, subject, message string) error {
	webhookURL := strField(cfg, "webhookUrl")
	if webhookURL == "" {
		return fmt.Errorf("a Webhook URL is required")
	}
	payload := map[string]any{"text": fmt.Sprintf("*%s*\n%s", subject, message)}
	resp, err := httpPostJSON(ctx, webhookURL, nil, payload)
	return checkTestResponse(resp, err, "Slack")
}

func sendGotifyTest(ctx context.Context, cfg map[string]any, subject, message string) error {
	base := strings.TrimRight(strField(cfg, "url"), "/")
	token := strField(cfg, "token")
	if base == "" || token == "" {
		return fmt.Errorf("a Server URL and Application Token are required")
	}
	endpoint := fmt.Sprintf("%s/message?token=%s", base, url.QueryEscape(token))
	payload := map[string]any{
		"title":    subject,
		"message":  message,
		"priority": int(numberField(cfg, "priority", 1)),
	}
	resp, err := httpPostJSON(ctx, endpoint, nil, payload)
	return checkTestResponse(resp, err, "Gotify")
}

func sendNtfyTest(ctx context.Context, cfg map[string]any, subject, message string) error {
	base := strings.TrimRight(strField(cfg, "url"), "/")
	topic := strField(cfg, "topic")
	if base == "" || topic == "" {
		return fmt.Errorf("a Server URL and Topic are required")
	}
	endpoint := base + "/" + topic

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(message))
	if err != nil {
		return err
	}
	req.Header.Set("Title", subject)
	if p := int(numberField(cfg, "priority", 3)); p > 0 {
		req.Header.Set("Priority", strconv.Itoa(p))
	}
	if tags := strField(cfg, "tags"); tags != "" {
		req.Header.Set("Tags", tags)
	}
	if boolField(cfg, "authMethodToken") && strField(cfg, "token") != "" {
		req.Header.Set("Authorization", "Bearer "+strField(cfg, "token"))
	} else if boolField(cfg, "authMethodUsernamePassword") && strField(cfg, "username") != "" {
		req.SetBasicAuth(strField(cfg, "username"), strField(cfg, "password"))
	}

	client := &http.Client{Timeout: notificationTestTimeout}
	resp, err := client.Do(req)
	return checkTestResponse(resp, err, "ntfy.sh")
}

func sendPushbulletTest(ctx context.Context, cfg map[string]any, subject, message string) error {
	token := strField(cfg, "accessToken")
	if token == "" {
		return fmt.Errorf("an Access Token is required")
	}
	payload := map[string]any{"type": "note", "title": subject, "body": message}
	if tag := strField(cfg, "channelTag"); tag != "" {
		payload["channel_tag"] = tag
	}
	resp, err := httpPostJSON(ctx, "https://api.pushbullet.com/v2/pushes", map[string]string{"Access-Token": token}, payload)
	return checkTestResponse(resp, err, "Pushbullet")
}

func sendPushoverTest(ctx context.Context, cfg map[string]any, subject, message string) error {
	token := strField(cfg, "accessToken")
	userKey := strField(cfg, "userToken")
	if token == "" || userKey == "" {
		return fmt.Errorf("an Application API Token and User or Group Key are required")
	}

	form := url.Values{}
	form.Set("token", token)
	form.Set("user", userKey)
	form.Set("title", subject)
	form.Set("message", message)
	if sound := strField(cfg, "sound"); sound != "" && sound != "none" {
		form.Set("sound", sound)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.pushover.net/1/messages.json", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: notificationTestTimeout}
	resp, err := client.Do(req)
	return checkTestResponse(resp, err, "Pushover")
}

var telegramMarkdownEscaper = strings.NewReplacer(
	"_", "\\_", "*", "\\*", "[", "\\[", "]", "\\]", "(", "\\(", ")", "\\)",
	"~", "\\~", "`", "\\`", ">", "\\>", "#", "\\#", "+", "\\+", "-", "\\-",
	"=", "\\=", "|", "\\|", "{", "\\{", "}", "\\}", ".", "\\.", "!", "\\!",
)

func sendTelegramTest(ctx context.Context, cfg map[string]any, subject, message string) error {
	token := strField(cfg, "botAPI")
	chatID := strField(cfg, "chatId")
	if token == "" || chatID == "" {
		return fmt.Errorf("a Bot Authorization Token and Chat ID are required")
	}

	payload := map[string]any{
		"chat_id":    chatID,
		"parse_mode": "MarkdownV2",
		"text":       fmt.Sprintf("*%s*\n%s", telegramMarkdownEscaper.Replace(subject), telegramMarkdownEscaper.Replace(message)),
	}
	if boolField(cfg, "sendSilently") {
		payload["disable_notification"] = true
	}
	if threadID := strField(cfg, "messageThreadId"); threadID != "" {
		payload["message_thread_id"] = threadID
	}

	endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", token)
	resp, err := httpPostJSON(ctx, endpoint, nil, payload)
	return checkTestResponse(resp, err, "Telegram")
}

// sendWebhookTest substitutes the handful of top-level template variables
// a test send can meaningfully fill in (there's no real media/request/
// issue to populate {{media}}/{{request}}/{{issue}} with) and POSTs the
// result - mirrors Seerr's own test route, which runs the same payload
// through its real KeyMap substitution with a synthetic TEST_NOTIFICATION
// payload.
func sendWebhookTest(ctx context.Context, cfg map[string]any, subject, message string) error {
	webhookURL := strField(cfg, "webhookUrl")
	payloadTemplate := strField(cfg, "jsonPayload")
	if webhookURL == "" || payloadTemplate == "" {
		return fmt.Errorf("a Webhook URL and JSON Payload are required")
	}

	body := strings.NewReplacer(
		"{{notification_type}}", "TEST_NOTIFICATION",
		"{{event}}", "Test Notification",
		"{{subject}}", subject,
		"{{message}}", message,
		"{{image}}", "",
	).Replace(payloadTemplate)

	if !json.Valid([]byte(body)) {
		return fmt.Errorf("the JSON Payload template is not valid JSON")
	}

	if boolField(cfg, "supportVariables") {
		webhookURL = strings.NewReplacer(
			"{{subject}}", url.QueryEscape(subject),
			"{{event}}", url.QueryEscape("Test Notification"),
		).Replace(webhookURL)
	}

	headers := map[string]string{}
	for _, h := range headerPairsField(cfg, "customHeaders") {
		headers[h.Key] = h.Value
	}
	if auth := strField(cfg, "authHeader"); auth != "" {
		headers["Authorization"] = auth
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, strings.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	client := &http.Client{Timeout: notificationTestTimeout}
	resp, err := client.Do(req)
	return checkTestResponse(resp, err, "the webhook")
}

// sendEmailTest opens a real SMTP connection and sends a plain-text test
// message to the requesting admin's own account email. Supports
// unencrypted, STARTTLS (opportunistic or required) and Implicit TLS -
// PGP-signing the message (the Advanced PGP Private Key/Password fields)
// is NOT implemented; those fields are persisted for real but never acted
// on by this test sender, an explicit documented gap (see this file's
// header comment and the NOTICE.md entry), not a silent omission.
func sendEmailTest(ctx context.Context, cfg map[string]any, subject, message, toAddress string) error {
	host := strField(cfg, "smtpHost")
	port := int(numberField(cfg, "smtpPort", 587))
	from := strField(cfg, "emailFrom")
	if host == "" || from == "" {
		return fmt.Errorf("an SMTP Host and Sender Address are required")
	}
	if toAddress == "" {
		return fmt.Errorf("your account has no email address to send the test to")
	}

	addr := fmt.Sprintf("%s:%d", host, port)
	secure := boolField(cfg, "secure")
	ignoreTLS := boolField(cfg, "ignoreTls")
	requireTLS := boolField(cfg, "requireTls")
	allowSelfSigned := boolField(cfg, "allowSelfSigned")

	dialer := &net.Dialer{Timeout: notificationTestTimeout}

	var conn net.Conn
	var err error
	if secure {
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{ServerName: host, InsecureSkipVerify: allowSelfSigned})
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("unable to connect to %s: %w", addr, err)
	}

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer client.Close()

	// Once the server advertises STARTTLS (or the user requires it), a
	// failed upgrade must be a hard error - never silently fall through
	// to authenticating over the still-unencrypted connection. An earlier
	// version of this check only errored when requireTLS was set, so an
	// "opportunistic" STARTTLS failure (the default encryption method)
	// was swallowed and credentials were sent in plaintext, which servers
	// like Outlook/Office 365 then reject with a confusing downstream
	// "Unrecognized authentication type" error that masked the real
	// STARTTLS failure (issue #231).
	if !secure && !ignoreTLS {
		if ok, _ := client.Extension("STARTTLS"); ok || requireTLS {
			if err := client.StartTLS(&tls.Config{ServerName: host, InsecureSkipVerify: allowSelfSigned}); err != nil {
				return fmt.Errorf("STARTTLS failed: %w", err)
			}
		}
	}

	if strField(cfg, "authMethod") == "oauth2" {
		account := strField(cfg, "oauthAccount")
		accessToken := strField(cfg, "oauthAccessToken")
		if account == "" || accessToken == "" {
			return fmt.Errorf("Microsoft sign-in has expired or been revoked - reconnect your account")
		}
		if err := client.Auth(&xoauth2Auth{username: account, accessToken: accessToken}); err != nil {
			return fmt.Errorf("SMTP authentication failed: %w", err)
		}
	} else if authUser := strField(cfg, "authUser"); authUser != "" {
		auth := smtp.PlainAuth("", authUser, strField(cfg, "authPass"), host)
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("SMTP authentication failed: %w", err)
		}
	}

	if err := client.Mail(from); err != nil {
		return err
	}
	if err := client.Rcpt(toAddress); err != nil {
		return err
	}
	wc, err := client.Data()
	if err != nil {
		return err
	}

	senderName := strField(cfg, "senderName")
	if senderName == "" {
		senderName = "Castrarium"
	}
	msg := fmt.Sprintf("From: %s <%s>\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s\r\n",
		senderName, from, toAddress, subject, message)
	if _, err := wc.Write([]byte(msg)); err != nil {
		return err
	}
	if err := wc.Close(); err != nil {
		return err
	}
	return client.Quit()
}
