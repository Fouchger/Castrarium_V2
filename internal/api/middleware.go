// Auth/permission helpers shared by the users and auth routes. requireUser
// factors out handleUsersMe's original session-lookup logic (issue #16) so
// every handler that needs "the logged-in user" uses the same check;
// requirePermission is a chi middleware wrapping internal/permission's
// Has, for routes that are admin/MANAGE_USERS-only (issue #25/#26).
//
// requireUser also accepts the Castrarium API key via an X-Api-Key header
// (issue #27/#28, ported from Seerr's own apiKey/service-account concept):
// a valid key authenticates the request as the instance owner, for
// external tools/automation that can't do a session login. There's no
// per-key permission scoping yet - like Seerr's, it's all-or-nothing.
package api

import (
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/Fouchger/Castrarium/internal/permission"
	"github.com/Fouchger/Castrarium/internal/user"
)

// requireUser looks up the session cookie's user, or an X-Api-Key header
// matching the configured API key (authenticated as the instance owner),
// writing a 401 and returning ok=false if neither is present/valid.
func (s *Server) requireUser(w http.ResponseWriter, r *http.Request) (*user.User, bool) {
	ctx := r.Context()

	if apiKey := r.Header.Get("X-Api-Key"); apiKey != "" {
		if s.settings.VerifyAPIKey(ctx, apiKey) {
			owner, err := s.users.GetOwner(ctx)
			if err == nil {
				return owner, true
			}
		}
		writeError(w, http.StatusUnauthorized, "Invalid API key.")
		return nil, false
	}

	userID := s.sessions.UserID(r)
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "You must be logged in.")
		return nil, false
	}

	u, err := s.users.GetByID(ctx, userID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "You must be logged in.")
		return nil, false
	}
	return u, true
}

// requirePermission 403s any request whose logged-in user lacks perm.
func (s *Server) requirePermission(perm int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, ok := s.requireUser(w, r)
			if !ok {
				return
			}
			if !permission.Has(u.Permissions, perm) {
				writeError(w, http.StatusForbidden, "You do not have permission to access this resource.")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// csrfProtect rejects state-changing requests that a browser marks as
// cross-site, defending the cookie-authenticated API against CSRF on top of
// the SameSite=Lax session cookie. A request is allowed when it:
//   - uses a safe method (GET/HEAD/OPTIONS), or
//   - authenticates with X-Api-Key (no ambient cookie to abuse), or
//   - carries Sec-Fetch-Site same-origin or none, or
//   - carries an Origin header whose host matches the request's host (as
//     seen directly or via X-Forwarded-Host from the reverse proxy).
//
// Requests with neither header (curl, server-to-server) carry no browser
// cookie risk and are allowed.
func csrfProtect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}
		if r.Header.Get("X-Api-Key") != "" {
			next.ServeHTTP(w, r)
			return
		}
		switch r.Header.Get("Sec-Fetch-Site") {
		case "same-origin", "none":
			next.ServeHTTP(w, r)
			return
		case "cross-site":
			writeError(w, http.StatusForbidden, "Cross-site request blocked.")
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && origin != "null" {
			u, err := url.Parse(origin)
			if err != nil || !hostMatches(u.Host, r) {
				writeError(w, http.StatusForbidden, "Cross-site request blocked.")
				return
			}
		} else if origin == "null" {
			writeError(w, http.StatusForbidden, "Cross-site request blocked.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func hostMatches(originHost string, r *http.Request) bool {
	if strings.EqualFold(originHost, r.Host) {
		return true
	}
	if fwd := r.Header.Get("X-Forwarded-Host"); fwd != "" && strings.EqualFold(originHost, fwd) {
		return true
	}
	return false
}

// clientIP is the caller's IP as resolved by the RealIP middleware (and, in
// the compose stack, set by nginx from the TCP peer), without the port.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
