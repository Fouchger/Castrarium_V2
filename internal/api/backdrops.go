// Ported from Seerr's GET /backdrops (server/routes/index.ts, MIT): this
// week's trending backdrop image paths, used by the Login page's
// background. A deliberately small slice of Phase 3's Discover work
// (issue #50) pulled forward just for Login - the fuller
// trending/discover/watchlist integration still belongs there.
package api

import "net/http"

func (s *Server) handleBackdrops(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// An admin-configured key (Settings > General) takes priority over
	// the TMDB_API_KEY env var, so self-hosters can set their own key
	// through the UI instead of editing deployment files - see #27/#28.
	var overrideKey string
	if g, err := s.settings.GetGeneral(ctx); err == nil {
		overrideKey = g.TMDBAPIKey
	}

	if !s.tmdb.Enabled(overrideKey) {
		writeJSON(w, http.StatusOK, []string{})
		return
	}

	backdrops, err := s.tmdb.TrendingBackdrops(ctx, overrideKey)
	if err != nil {
		writeJSON(w, http.StatusOK, []string{})
		return
	}

	writeJSON(w, http.StatusOK, backdrops)
}
