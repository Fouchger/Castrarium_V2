// Discover sliders for the home page, ported from Seerr's
// server/routes/discover.ts (MIT): same paths under /discover and the same
// result shape. Only the TMDB-backed lists exist so far; "Recently Added",
// "Recent Requests" and the watchlist need the library and Requests (Phase 3).
package api

import (
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

func (s *Server) mountDiscover(r chi.Router) {
	r.Route("/discover", func(r chi.Router) {
		r.Get("/trending", s.discover("/trending/all/day", "", nil))
		r.Get("/movies", s.discover("/discover/movie", "movie", popular))
		r.Get("/movies/upcoming", s.discover("/discover/movie", "movie", upcoming("primary_release_date.gte")))
		r.Get("/tv", s.discover("/discover/tv", "tv", popular))
		r.Get("/tv/upcoming", s.discover("/discover/tv", "tv", upcoming("first_air_date.gte")))
	})
}

func popular() url.Values { return url.Values{"sort_by": {"popularity.desc"}} }

func upcoming(dateParam string) func() url.Values {
	return func() url.Values {
		v := popular()
		v.Set(dateParam, time.Now().UTC().Format("2006-01-02"))
		return v
	}
}

func (s *Server) discover(path, mediaType string, params func() url.Values) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.requireUser(w, r); !ok {
			return
		}
		key := ""
		if g, err := s.settings.GetGeneral(r.Context()); err == nil {
			key = g.TMDBAPIKey
		}
		if !s.tmdb.Enabled(key) {
			writeError(w, http.StatusServiceUnavailable, "No TMDB API key is configured.")
			return
		}

		q := url.Values{}
		if params != nil {
			q = params()
		}
		if p, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && p > 0 && p <= 500 {
			q.Set("page", strconv.Itoa(p))
		}
		page, err := s.tmdb.List(r.Context(), key, path, mediaType, q)
		if err != nil {
			writeError(w, http.StatusBadGateway, "Unable to load results from TMDB.")
			return
		}
		writeJSON(w, http.StatusOK, page)
	}
}
