// Route structure ported from Seerr's server/routes/user/index.ts and the
// `router.use('/user', isAuthenticated(), user)` mount in
// server/routes/index.ts (MIT). Castrarium pluralizes to /users to also
// cover the Users Management list (issue #25/#26); the current user's own
// profile (issue #21/#22) lives at /users/me. Handlers are scaffolded here.
package api

import "github.com/go-chi/chi/v5"

func (s *Server) mountUsers(r chi.Router) {
	r.Route("/users", func(r chi.Router) {
		r.Get("/", scaffold("users.list"))
		r.Get("/me", scaffold("users.me"))
		r.Get("/{userID}", scaffold("users.get"))
	})
}
