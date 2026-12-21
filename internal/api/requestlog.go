package api

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"

	"github.com/Fouchger/Castrarium/internal/hostconfig"
)

// requestLogger logs every request, or only failed ones at the "warn" log
// level.
func requestLogger(next http.Handler) http.Handler {
	all := middleware.Logger(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hostconfig.LogAllRequests() {
			all.ServeHTTP(w, r)
			return
		}
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		if ww.Status() >= http.StatusBadRequest {
			slog.Warn("request failed", "method", r.Method, "path", r.URL.Path, "status", ww.Status())
		}
	})
}
