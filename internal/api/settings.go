// Route structure ported from Seerr's server/routes/settings/index.ts sub-
// router mount in server/routes/index.ts (MIT): one /settings sub-router
// with a path per subsection. User management has its own top-level
// /users routes (see users.go); the rest are scaffolded here per the
// Settings subsections in the wiki's Pages-and-Subpages table.
package api

import "github.com/go-chi/chi/v5"

func (s *Server) mountSettings(r chi.Router) {
	r.Route("/settings", func(r chi.Router) {
		r.Get("/general", scaffold("settings.general"))
		r.Put("/general", scaffold("settings.general"))
		r.Get("/notifications", scaffold("settings.notifications"))
		r.Get("/media-servers", scaffold("settings.mediaServers"))
		r.Post("/media-servers/test", scaffold("settings.mediaServers.test"))
		r.Get("/about", scaffold("settings.about"))
	})
}
