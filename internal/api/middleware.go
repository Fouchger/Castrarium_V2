// Auth/permission helpers shared by the users and auth routes. requireUser
// factors out handleUsersMe's original session-lookup logic (issue #16) so
// every handler that needs "the logged-in user" uses the same check;
// requirePermission is a chi middleware wrapping internal/permission's
// Has, for routes that are admin/MANAGE_USERS-only (issue #25/#26).
package api

import (
	"net/http"

	"github.com/Fouchger/Castrarium/internal/permission"
	"github.com/Fouchger/Castrarium/internal/user"
)

// requireUser looks up the session cookie's user, writing a 401 and
// returning ok=false if there is none.
func (s *Server) requireUser(w http.ResponseWriter, r *http.Request) (*user.User, bool) {
	userID := s.sessions.UserID(r)
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "You must be logged in.")
		return nil, false
	}

	u, err := s.users.GetByID(r.Context(), userID)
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
