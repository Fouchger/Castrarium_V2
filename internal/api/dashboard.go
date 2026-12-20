// New concept for Castrarium (issue #19/#20) - informed by Seerr's home
// page and autobrr's Dashboard screen, but not a direct port of either,
// since both of those show data from systems Castrarium hasn't built yet
// (Seerr's Recent Requests/Recently Added/Watchlist need Phase 3's
// Discover/Requests; autobrr's release-automation stats need Phase 11).
// Aggregates whatever's genuinely available right now - DB/Redis health
// and a user count - and degrades each field independently rather than
// failing the whole response if one dependency is down.
package api

import "net/http"

type dashboardResponse struct {
	DBHealthy    bool `json:"dbHealthy"`
	RedisHealthy bool `json:"redisHealthy"`
	UserCount    int  `json:"userCount"`
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireUser(w, r); !ok {
		return
	}

	ctx := r.Context()
	resp := dashboardResponse{}

	resp.DBHealthy = s.db.Ping(ctx) == nil
	resp.RedisHealthy = s.redis.Ping(ctx).Err() == nil

	if count, err := s.users.Count(ctx); err == nil {
		resp.UserCount = count
	}

	writeJSON(w, http.StatusOK, resp)
}
