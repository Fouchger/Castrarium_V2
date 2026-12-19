package api

import "net/http"

// scaffold marks an endpoint whose route exists for Phase 2 wiring but whose
// real handler ships in its own tracking issue (see the parent App Shell -
// Base Routing & API Scaffolding issue and the wiki's Pages-and-Subpages
// site map). It mirrors the placeholder response handleStatus already used.
func scaffold(area string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"area":   area,
			"status": "scaffold",
		})
	}
}
