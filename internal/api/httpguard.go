package api

import (
	"net"
	"net/http"
	"strings"
)

// maxRequestBody caps every API request body. Handlers only accept small
// JSON documents; nothing legitimate comes close.
const maxRequestBody = 1 << 20 // 1 MiB

// limitBody bounds request bodies so a client can't stream gigabytes into a
// handler's JSON decoder.
func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
		}
		next.ServeHTTP(w, r)
	})
}

// securityHeaders sets conservative response headers on every API reply.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// trustedRealIP replaces chi's RealIP, which believes X-Real-IP /
// X-Forwarded-For from anyone and so lets any client pick the address that
// rate limits and logs see. Here the headers are only honoured when the
// direct TCP peer is inside trusted (the reverse proxy); otherwise
// RemoteAddr is left alone.
//
// Behind a trusted proxy, X-Real-IP wins (the bundled nginx overwrites it
// with $remote_addr); otherwise X-Forwarded-For is walked from the right,
// skipping trusted proxies, and the first untrusted hop is the client.
func trustedRealIP(trusted []*net.IPNet) func(http.Handler) http.Handler {
	contains := func(ip net.IP) bool {
		for _, n := range trusted {
			if n.Contains(ip) {
				return true
			}
		}
		return false
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			peerHost, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				peerHost = r.RemoteAddr
			}
			if peer := net.ParseIP(peerHost); peer != nil && contains(peer) {
				if ip := clientFromHeaders(r, contains); ip != "" {
					r.RemoteAddr = ip
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func clientFromHeaders(r *http.Request, trusted func(net.IP) bool) string {
	if v := strings.TrimSpace(r.Header.Get("X-Real-IP")); net.ParseIP(v) != nil {
		return v
	}
	xff := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	for i := len(xff) - 1; i >= 0; i-- {
		hop := strings.TrimSpace(xff[i])
		ip := net.ParseIP(hop)
		if ip == nil {
			return ""
		}
		if !trusted(ip) {
			return hop
		}
	}
	return ""
}
