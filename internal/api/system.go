// System is unified and app-wide (wiki: Pages-and-Subpages, rule 4) rather
// than one System page per domain the way the source *arr apps each have
// their own - so this sub-router has no single upstream source. Its shape
// follows the shared *arr System pattern (Status/Tasks/Backup/Updates/
// Events/Logs) plus Seerr's Jobs & Cache settings, folded into one route
// tree. Handlers are scaffolded here; real ones land in issues #35-45.
package api

import "github.com/go-chi/chi/v5"

func (s *Server) mountSystem(r chi.Router) {
	r.Route("/system", func(r chi.Router) {
		r.Get("/status", scaffold("system.status"))
		r.Get("/tasks", scaffold("system.tasks"))
		r.Post("/tasks/{taskID}/trigger", scaffold("system.tasks.trigger"))
		r.Get("/backup", scaffold("system.backup"))
		r.Post("/backup", scaffold("system.backup.trigger"))
		r.Get("/updates", scaffold("system.updates"))
		r.Get("/events", scaffold("system.events"))
		r.Get("/logs", scaffold("system.logs"))
	})
}
