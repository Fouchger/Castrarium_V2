// Ported from Seerr's GET /backdrops (server/routes/index.ts, MIT): this
// week's trending backdrop image paths, used by the Login page's
// background. A deliberately small slice of Phase 3's Discover work
// (issue #50) pulled forward just for Login - the fuller
// trending/discover/watchlist integration still belongs there.
package api

import "net/http"

func (s *Server) handleBackdrops(w http.ResponseWriter, r *http.Request) {
	if !s.tmdb.Enabled() {
		writeJSON(w, http.StatusOK, []string{})
		return
	}

	backdrops, err := s.tmdb.TrendingBackdrops(r.Context())
	if err != nil {
		writeJSON(w, http.StatusOK, []string{})
		return
	}

	writeJSON(w, http.StatusOK, backdrops)
}
