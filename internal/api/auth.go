// Route structure ported from Seerr's server/routes/auth.ts and the
// `router.use('/auth', authRoutes)` mount in server/routes/index.ts (MIT):
// login and logout under their own sub-router. Handlers are scaffolded
// here; media-server auth lands in issue #16.
package api

import "github.com/go-chi/chi/v5"

func (s *Server) mountAuth(r chi.Router) {
	r.Route("/auth", func(r chi.Router) {
		r.Post("/login", scaffold("auth.login"))
		r.Post("/logout", scaffold("auth.logout"))
	})
}
