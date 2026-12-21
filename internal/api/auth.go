// Route structure ported from Seerr's server/routes/auth.ts and the
// `router.use('/auth', authRoutes)` mount in server/routes/index.ts (MIT):
// login and logout under their own sub-router.
//
// /local and /plex are real: local sign-in checks a bcrypt-hashed password,
// and /plex looks up the Plex.tv account behind an auth token (the OAuth
// PIN exchange itself happens client-side, same as Seerr - see
// web/src/lib/plexOAuth.ts). The first user ever created becomes admin,
// matching Seerr's own bootstrap behavior.
//
// Deviation (wiki rule 1): Seerr's /plex also lets a *new* Plex account in
// automatically if it has library access on the configured server, and
// /jellyfin authenticates directly against a configured Jellyfin/Emby
// server. Neither is possible yet - Settings > Media Servers (#29/#30)
// doesn't exist to configure a server against. Until then, /plex only
// signs in accounts that already have a Castrarium user, and /jellyfin
// returns a clear "not configured" error.
package api

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/Fouchger/Castrarium/internal/auth"
	"github.com/Fouchger/Castrarium/internal/permission"
	"github.com/Fouchger/Castrarium/internal/user"
)

func (s *Server) mountAuth(r chi.Router) {
	r.Route("/auth", func(r chi.Router) {
		r.Post("/local", s.handleAuthLocal)
		r.Post("/plex", s.handleAuthPlex)
		r.Post("/jellyfin", s.handleAuthJellyfin)
		r.Post("/logout", s.handleAuthLogout)
		r.Post("/logout-all", s.handleAuthLogoutAll)
		r.Post("/reset-password", s.handleAuthResetPasswordRequest)
		r.Post("/reset-password/{token}", s.handleAuthResetPasswordComplete)
	})
}

// Login throttling: per-IP attempts and per-account failures per window.
const (
	loginWindow       = 15 * time.Minute
	loginIPLimit      = 30
	loginAccountLimit = 10
	resetIPLimit      = 10
	resetAccountLimit = 3
)

// throttle counts one attempt against key and writes a 429 (returning
// false) once limit is exceeded within window.
func (s *Server) throttle(w http.ResponseWriter, r *http.Request, key string, limit int, window time.Duration) bool {
	ok, wait := s.limiter.Hit(r.Context(), key, limit, window)
	if !ok {
		tooManyRequests(w, wait)
	}
	return ok
}

func tooManyRequests(w http.ResponseWriter, wait time.Duration) {
	secs := int(wait.Seconds())
	if secs < 1 {
		secs = 1
	}
	w.Header().Set("Retry-After", strconv.Itoa(secs))
	writeError(w, http.StatusTooManyRequests, "Too many attempts. Please try again later.")
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func publicUser(u *user.User) map[string]any {
	return map[string]any{
		"id":           u.ID,
		"email":        u.Email,
		"displayName":  u.DisplayName,
		"avatar":       u.Avatar,
		"isAdmin":      u.IsAdmin,
		"isOwner":      u.IsOwner,
		"permissions":  u.Permissions,
		"hasPassword":  u.PasswordHash != nil,
		"createdAt":    u.CreatedAt,
		"plexUsername": u.PlexUsername,
	}
}

func (s *Server) handleAuthLocal(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Email == "" || body.Password == "" {
		writeError(w, http.StatusBadRequest, "You must provide both an email address and a password.")
		return
	}

	ctx := r.Context()
	email := strings.ToLower(strings.TrimSpace(body.Email))
	ipKey := auth.Key("login-ip", clientIP(r))
	acctKey := auth.Key("login-acct", email)

	if !s.throttle(w, r, ipKey, loginIPLimit, loginWindow) {
		return
	}
	// Per-account lockout: counts failures only, so the real owner's
	// successful logins never trip it, but an attacker guessing passwords
	// (from any number of IPs) is stopped.
	if blocked, wait := s.limiter.Blocked(ctx, acctKey, loginAccountLimit); blocked {
		tooManyRequests(w, wait)
		return
	}

	u, err := s.users.GetByEmail(ctx, body.Email)
	var hash *string
	if err == nil {
		hash = u.PasswordHash
	}
	// Always one bcrypt comparison, whether or not the email exists.
	if ok := auth.CheckPasswordConstantTime(hash, body.Password); err != nil || !ok {
		s.limiter.Hit(ctx, acctKey, loginAccountLimit, loginWindow)
		writeError(w, http.StatusForbidden, "Access denied.")
		return
	}
	s.limiter.Reset(ctx, acctKey)

	if err := s.sessions.Create(ctx, w, r, u.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to authenticate.")
		return
	}

	writeJSON(w, http.StatusOK, publicUser(u))
}

func (s *Server) handleAuthPlex(w http.ResponseWriter, r *http.Request) {
	if !s.throttle(w, r, auth.Key("plex-ip", clientIP(r)), loginIPLimit, loginWindow) {
		return
	}
	var body struct {
		AuthToken string `json:"authToken"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.AuthToken == "" {
		writeError(w, http.StatusBadRequest, "Authentication token required.")
		return
	}

	account, err := auth.GetPlexAccount(body.AuthToken)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to authenticate.")
		return
	}

	ctx := r.Context()
	plexID := strconv.Itoa(account.ID)

	existing, err := s.users.GetByPlexID(ctx, plexID)
	if err != nil {
		existing, err = s.users.GetByEmail(ctx, account.Email)
	}

	var u *user.User
	switch {
	case err == nil && existing != nil:
		u = existing
		if u.PlexID == nil {
			_ = s.users.UpdatePlexIdentity(ctx, u.ID, &plexID, &account.Username, &body.AuthToken, &account.Thumb)
		}
	default:
		count, countErr := s.users.Count(ctx)
		if countErr != nil {
			writeError(w, http.StatusInternalServerError, "Unable to authenticate.")
			return
		}
		if count != 0 {
			// Not yet imported, and we can't check server library access
			// without Settings > Media Servers - see the deviation note above.
			writeError(w, http.StatusForbidden, "Access denied.")
			return
		}

		// First-user bootstrap. If CASTRARIUM_SETUP_TOKEN is set, the caller
		// must present it (X-Setup-Token), so a freshly exposed instance
		// can't be claimed by whoever logs in first.
		if want := os.Getenv("CASTRARIUM_SETUP_TOKEN"); want != "" &&
			subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Setup-Token")), []byte(want)) != 1 {
			writeError(w, http.StatusForbidden, "A valid setup token is required to create the first account.")
			return
		}

		u = &user.User{
			Email:        account.Email,
			DisplayName:  account.Username,
			PlexID:       &plexID,
			PlexUsername: &account.Username,
			PlexToken:    &body.AuthToken,
			Avatar:       &account.Thumb,
			IsAdmin:      true,
			Permissions:  int64(permission.Admin),
		}
		// Atomic: only one concurrent bootstrap can win.
		if err := s.users.CreateOwner(ctx, u); err != nil {
			if errors.Is(err, user.ErrOwnerExists) {
				writeError(w, http.StatusForbidden, "Access denied.")
				return
			}
			writeError(w, http.StatusInternalServerError, "Unable to authenticate.")
			return
		}
	}

	if err := s.sessions.Create(ctx, w, r, u.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to authenticate.")
		return
	}

	writeJSON(w, http.StatusOK, publicUser(u))
}

func (s *Server) handleAuthJellyfin(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotImplemented, "No media server is configured yet.")
}

func (s *Server) handleAuthLogout(w http.ResponseWriter, r *http.Request) {
	s.sessions.Destroy(w, r)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleAuthResetPasswordRequest ported from Seerr's server/routes/auth.ts
// '/reset-password' (MIT). Always returns 200 regardless of whether the
// email exists, so the response itself never reveals which emails are
// registered.
//
// Deviation (wiki rule 1): Seerr emails the reset link via its
// notification-agent system, which Castrarium hasn't built yet (Settings >
// Notifications is still a stub, like the TMDB-key gradual-degradation
// pattern elsewhere in this codebase) - so the link is logged server-side
// instead of mailed.
func (s *Server) handleAuthResetPasswordRequest(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	if body.Email != "" {
		email := strings.ToLower(strings.TrimSpace(body.Email))
		// Throttle per IP and per target email, but always answer 200 so the
		// response never reveals whether the email is registered.
		ipOK, _ := s.limiter.Hit(r.Context(), auth.Key("reset-ip", clientIP(r)), resetIPLimit, loginWindow)
		acctOK, _ := s.limiter.Hit(r.Context(), auth.Key("reset-acct", email), resetAccountLimit, loginWindow)
		if ipOK && acctOK {
			if u, err := s.users.GetByEmail(r.Context(), body.Email); err == nil {
				// The token is deliberately NOT logged. With no mailer, an
				// admin generates a reset link from Users > (user) instead
				// (POST /users/{id}/reset-password-link).
				slog.Info("password reset requested", "userId", u.ID,
					"note", "no mailer configured; an admin can generate a reset link for this user")
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleAuthResetPasswordComplete ported from Seerr's server/routes/auth.ts
// '/reset-password/:guid' (MIT), same 8-character minimum and message.
func (s *Server) handleAuthResetPasswordComplete(w http.ResponseWriter, r *http.Request) {
	if !s.throttle(w, r, auth.Key("reset-complete-ip", clientIP(r)), loginIPLimit, loginWindow) {
		return
	}
	token := chi.URLParam(r, "token")

	var body struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Password) < 8 {
		writeError(w, http.StatusBadRequest, "Password must be at least 8 characters long.")
		return
	}

	ctx := r.Context()
	userID, err := s.resetTokens.UserID(ctx, token)
	if err != nil || userID == "" {
		writeError(w, http.StatusBadRequest, "Invalid or expired password reset link.")
		return
	}

	hash, err := auth.HashPassword(body.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to reset password.")
		return
	}

	if err := s.users.UpdatePasswordHash(ctx, userID, hash); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to reset password.")
		return
	}
	_ = s.resetTokens.Delete(ctx, token)
	// A reset signs the account out everywhere, including whoever knew the old password.
	_ = s.sessions.RevokeUser(ctx, userID, nil)

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleAuthLogoutAll signs the current user out of every session on every
// device ("sign out everywhere"), including this one.
func (s *Server) handleAuthLogoutAll(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if err := s.sessions.RevokeUser(r.Context(), u.ID, nil); err != nil {
		writeError(w, http.StatusInternalServerError, "Unable to sign out.")
		return
	}
	s.sessions.Destroy(w, r)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
