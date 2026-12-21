package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCSRFProtect(t *testing.T) {
	h := csrfProtect(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))

	cases := []struct {
		name    string
		method  string
		headers map[string]string
		want    int
	}{
		{"GET always ok", "GET", map[string]string{"Origin": "https://evil.example"}, 200},
		{"POST no browser headers (curl)", "POST", nil, 200},
		{"POST same origin header", "POST", map[string]string{"Origin": "http://castrarium.local:6969"}, 200},
		{"POST forwarded host match", "POST", map[string]string{"Origin": "https://media.example.com", "X-Forwarded-Host": "media.example.com"}, 200},
		{"POST foreign origin", "POST", map[string]string{"Origin": "https://evil.example"}, 403},
		{"POST null origin", "POST", map[string]string{"Origin": "null"}, 403},
		{"POST sec-fetch cross-site", "POST", map[string]string{"Sec-Fetch-Site": "cross-site"}, 403},
		{"POST sec-fetch same-origin", "POST", map[string]string{"Sec-Fetch-Site": "same-origin"}, 200},
		{"POST api key bypass", "POST", map[string]string{"X-Api-Key": "k", "Origin": "https://evil.example"}, 200},
		{"DELETE foreign origin", "DELETE", map[string]string{"Origin": "https://evil.example"}, 403},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(c.method, "http://castrarium.local:6969/api/v1/users", nil)
			for k, v := range c.headers {
				req.Header.Set(k, v)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != c.want {
				t.Fatalf("got %d, want %d", rec.Code, c.want)
			}
		})
	}
}
