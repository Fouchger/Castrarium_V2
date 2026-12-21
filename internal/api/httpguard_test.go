package api

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func mustNets(t *testing.T, cidrs ...string) []*net.IPNet {
	t.Helper()
	var out []*net.IPNet
	for _, c := range cidrs {
		_, n, err := net.ParseCIDR(c)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, n)
	}
	return out
}

func TestTrustedRealIP(t *testing.T) {
	trusted := mustNets(t, "10.0.0.0/8", "127.0.0.0/8")
	var got string
	h := trustedRealIP(trusted)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.RemoteAddr }))

	cases := []struct {
		name, peer, realIP, xff, want string
	}{
		{"untrusted peer cannot spoof X-Real-IP", "203.0.113.9:5555", "1.2.3.4", "", "203.0.113.9:5555"},
		{"untrusted peer cannot spoof XFF", "203.0.113.9:5555", "", "1.2.3.4", "203.0.113.9:5555"},
		{"trusted proxy X-Real-IP", "10.1.2.3:4444", "198.51.100.7", "", "198.51.100.7"},
		{"trusted proxy XFF skips trusted hops", "10.1.2.3:4444", "", "6.6.6.6, 198.51.100.7, 10.9.9.9", "198.51.100.7"},
		{"trusted proxy no headers", "10.1.2.3:4444", "", "", "10.1.2.3:4444"},
		{"garbage header ignored", "10.1.2.3:4444", "not-an-ip", "", "10.1.2.3:4444"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/", nil)
			req.RemoteAddr = c.peer
			if c.realIP != "" {
				req.Header.Set("X-Real-IP", c.realIP)
			}
			if c.xff != "" {
				req.Header.Set("X-Forwarded-For", c.xff)
			}
			h.ServeHTTP(httptest.NewRecorder(), req)
			if got != c.want {
				t.Fatalf("got %q want %q", got, c.want)
			}
		})
	}
}

func TestLimitBodyAndHeaders(t *testing.T) {
	h := securityHeaders(limitBody(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := make([]byte, maxRequestBody+10)
		n, err := r.Body.Read(buf)
		for err == nil {
			var m int
			m, err = r.Body.Read(buf[n:])
			n += m
		}
		if n > maxRequestBody {
			t.Errorf("read %d bytes, over the limit", n)
		}
		w.WriteHeader(http.StatusOK)
	})))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/", strings.NewReader(strings.Repeat("x", maxRequestBody+100))))
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing nosniff header")
	}
}
