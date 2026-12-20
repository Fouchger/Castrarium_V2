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
	"net/http"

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
