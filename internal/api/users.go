// Route structure ported from Seerr's server/routes/user/index.ts and the
// `router.use('/user', isAuthenticated(), user)` mount in
// server/routes/index.ts (MIT). Castrarium pluralizes to /users to also
// cover the Users Management list (issue #25/#26); the current user's own
// profile (issue #21/#22) lives at /users/me, which is real now that
// sessions exist (issue #16) - list/get-by-id are still scaffolded.
package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (s *Server) mountUsers(r chi.Router) {
	r.Route("/users", func(r chi.Router) {
		r.Get("/", scaffold("users.list"))
		r.Get("/me", s.handleUsersMe)
		r.Get("/{userID}", scaffold("users.get"))
	})
}

func (s *Server) handleUsersMe(w http.ResponseWriter, r *http.Request) {
	userID := s.sessions.UserID(r)
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "You must be logged in.")
		return
	}

	u, err := s.users.GetByID(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "You must be logged in.")
		return
	}

	writeJSON(w, http.StatusOK, publicUser(u))
}
