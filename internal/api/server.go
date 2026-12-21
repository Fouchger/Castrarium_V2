// Package api implements Castrarium's HTTP server.
package api

import (
	"encoding/json"
	"net"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/Fouchger/Castrarium/internal/auth"
	"github.com/Fouchger/Castrarium/internal/permission"
	"github.com/Fouchger/Castrarium/internal/settings"
	"github.com/Fouchger/Castrarium/internal/tmdb"
	"github.com/Fouchger/Castrarium/internal/user"
	"github.com/Fouchger/Castrarium/internal/version"
)

// Server bundles the dependencies HTTP handlers need.
type Server struct {
	db          *pgxpool.Pool
	redis       *redis.Client
	users       *user.Repository
	sessions    *auth.SessionStore
	resetTokens *auth.ResetStore
	limiter     *auth.RateLimiter
	settings    *settings.Repository
	tmdb        *tmdb.Client
}

// New builds a Server and its router. tmdbAPIKey may be empty - TMDB-backed
// endpoints degrade gracefully rather than erroring when it is.
func New(db *pgxpool.Pool, rdb *redis.Client, tmdbAPIKey string, trustedProxies []*net.IPNet) http.Handler {
	s := &Server{
		db:          db,
		redis:       rdb,
		users:       user.NewRepository(db),
		sessions:    auth.NewSessionStore(rdb),
		resetTokens: auth.NewResetStore(rdb),
		limiter:     auth.NewRateLimiter(rdb),
		settings:    settings.NewRepository(db),
		tmdb:        tmdb.New(tmdbAPIKey),
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(trustedRealIP(trustedProxies))
	r.Use(securityHeaders)
	r.Use(limitBody)
	r.Use(requestLogger)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", s.handleHealthz)
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(csrfProtect)
		r.Get("/status", s.handleStatus)
		r.Get("/openapi.yaml", handleOpenAPI)
		r.Get("/user", s.requirePermission(int64(permission.ManageUsers))(http.HandlerFunc(s.handleUsersList)).ServeHTTP)
		r.Get("/user/{userID}", s.handleUsersGet)
		r.Get("/backdrops", s.handleBackdrops)
		r.Get("/dashboard", s.handleDashboard)
		s.mountAuth(r)
		s.mountUsers(r)
		s.mountSettings(r)
		s.mountSystem(r)
		s.mountDiscover(r)
	})

	return r
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	if err := s.db.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "db unavailable"})
		return
	}
	if err := s.redis.Ping(ctx).Err(); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "redis unavailable"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleStatus is intentionally unauthenticated - the Login page and the
// app shell's brand name (web/src/lib/appInfo.ts) both need appTitle
// before a session exists.
func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	appTitle := "Castrarium"
	if g, err := s.settings.GetGeneral(r.Context()); err == nil && g.AppTitle != "" {
		appTitle = g.AppTitle
	}

	// Public sign-in policy so the Login page knows which forms to show.
	localLogin := true
	if us, err := s.settings.GetUserSettings(r.Context()); err == nil {
		localLogin = us.LocalLogin
	}
	mediaServerType := ""
	if ms, err := s.settings.GetMediaServers(r.Context()); err == nil {
		mediaServerType = ms.Type
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"service":         "castrarium",
		"status":          "ok",
		"version":         version.Version,
		"commitTag":       version.CommitTag,
		"updateAvailable": false,
		"commitsBehind":   0,
		"restartRequired": s.restartRequired(r),
		"appTitle":        appTitle,
		"localLogin":      localLogin,
		"mediaServerType": mediaServerType,
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
