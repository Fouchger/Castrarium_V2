package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Fouchger/Castrarium/internal/auth"
	"github.com/Fouchger/Castrarium/internal/permission"
	"github.com/Fouchger/Castrarium/internal/testutil"
	"github.com/Fouchger/Castrarium/internal/user"
)

// newTestServer boots the real router on a migrated database and miniredis,
// with an owner (owner@example.test / correct-horse-battery) already created.
func newTestServer(t *testing.T) (http.Handler, *user.Repository) {
	t.Helper()
	pool := testutil.Pool(t)
	rdb := testutil.Redis(t)
	h := New(pool, rdb, "", nil)

	repo := user.NewRepository(pool)
	hash, err := auth.HashPassword("correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	owner := &user.User{
		Email: "owner@example.test", DisplayName: "Owner", PasswordHash: &hash,
		IsAdmin: true, Permissions: int64(permission.Admin),
	}
	if err := repo.CreateOwner(context.Background(), owner); err != nil {
		t.Fatal(err)
	}
	return h, repo
}

func doJSON(h http.Handler, method, path string, body any, cookie *http.Cookie, hdr map[string]string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func sessionCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.CookieName && c.Value != "" {
			return c
		}
	}
	t.Fatalf("no session cookie in response (status %d): %s", rec.Code, rec.Body.String())
	return nil
}

func login(t *testing.T, h http.Handler, email, password string) *httptest.ResponseRecorder {
	return doJSON(h, http.MethodPost, "/api/v1/auth/local", map[string]string{"email": email, "password": password}, nil, nil)
}

func TestLocalLoginSessionAndLogoutAll(t *testing.T) {
	h, _ := newTestServer(t)

	rec := login(t, h, "owner@example.test", "correct-horse-battery")
	if rec.Code != http.StatusOK {
		t.Fatalf("login: %d %s", rec.Code, rec.Body.String())
	}
	c1 := sessionCookie(t, rec)
	c2 := sessionCookie(t, login(t, h, "owner@example.test", "correct-horse-battery"))

	if rec := doJSON(h, http.MethodGet, "/api/v1/users/me", nil, c1, nil); rec.Code != http.StatusOK {
		t.Fatalf("/users/me with session: %d", rec.Code)
	}
	if rec := doJSON(h, http.MethodGet, "/api/v1/users/me", nil, nil, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("/users/me anonymous: %d, want 401", rec.Code)
	}

	// Signing out everywhere revokes the other device's session too.
	if rec := doJSON(h, http.MethodPost, "/api/v1/auth/logout-all", nil, c1, nil); rec.Code != http.StatusOK {
		t.Fatalf("logout-all: %d", rec.Code)
	}
	if rec := doJSON(h, http.MethodGet, "/api/v1/users/me", nil, c2, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("second session still valid after logout-all: %d", rec.Code)
	}
}

func TestLoginRejectsBadPasswordAndLocksAccount(t *testing.T) {
	h, _ := newTestServer(t)

	for i := 0; i < loginAccountLimit; i++ {
		if rec := login(t, h, "owner@example.test", "wrong-password"); rec.Code != http.StatusForbidden {
			t.Fatalf("attempt %d: %d, want 403", i, rec.Code)
		}
	}
	// Past the limit even the right password is refused until the window ends.
	if rec := login(t, h, "owner@example.test", "correct-horse-battery"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("locked account: %d, want 429", rec.Code)
	}
}

func TestCSRFBlocksCrossSiteWrites(t *testing.T) {
	h, _ := newTestServer(t)
	rec := doJSON(h, http.MethodPost, "/api/v1/auth/local",
		map[string]string{"email": "owner@example.test", "password": "correct-horse-battery"}, nil,
		map[string]string{"Sec-Fetch-Site": "cross-site"})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site login: %d, want 403", rec.Code)
	}
}

func TestUserManagementRequiresPermission(t *testing.T) {
	h, repo := newTestServer(t)
	hash, _ := auth.HashPassword("another-long-password")
	plain := &user.User{Email: "plain@example.test", DisplayName: "Plain", PasswordHash: &hash, Permissions: int64(permission.Request)}
	if err := repo.Create(context.Background(), plain); err != nil {
		t.Fatal(err)
	}
	cookie := sessionCookie(t, login(t, h, "plain@example.test", "another-long-password"))

	if rec := doJSON(h, http.MethodGet, "/api/v1/users", nil, cookie, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("list users as plain user: %d, want 403", rec.Code)
	}
	if rec := doJSON(h, http.MethodGet, "/api/v1/settings/users", nil, cookie, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("user settings as plain user: %d, want 403", rec.Code)
	}
}

func TestUserSettingsRoundTripAndValidation(t *testing.T) {
	h, _ := newTestServer(t)
	cookie := sessionCookie(t, login(t, h, "owner@example.test", "correct-horse-battery"))

	rec := doJSON(h, http.MethodGet, "/api/v1/settings/users", nil, cookie, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get: %d %s", rec.Code, rec.Body.String())
	}
	var s map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil {
		t.Fatal(err)
	}

	s["movieQuotaLimit"] = 3
	s["movieQuotaDays"] = 14
	if rec := doJSON(h, http.MethodPut, "/api/v1/settings/users", s, cookie, nil); rec.Code != http.StatusOK {
		t.Fatalf("put: %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(h, http.MethodGet, "/api/v1/settings/users", nil, cookie, nil)
	var got map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	if got["movieQuotaLimit"] != float64(3) || got["movieQuotaDays"] != float64(14) {
		t.Fatalf("quota not persisted: %v", got)
	}

	// Out-of-range quotas and disabling every sign-in method are rejected.
	s["movieQuotaLimit"] = 1000000
	if rec := doJSON(h, http.MethodPut, "/api/v1/settings/users", s, cookie, nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("huge quota: %d, want 400", rec.Code)
	}
	s["movieQuotaLimit"] = 3
	s["localLogin"], s["newPlexLogin"], s["newJellyfinLogin"] = false, false, false
	if rec := doJSON(h, http.MethodPut, "/api/v1/settings/users", s, cookie, nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("no sign-in method: %d, want 400 (%s)", rec.Code, rec.Body.String())
	}
}

func TestSeerrCompatibleEndpoints(t *testing.T) {
	h, _ := newTestServer(t)

	get := func(path string, cookie *http.Cookie) map[string]any {
		rec := doJSON(h, http.MethodGet, path, nil, cookie, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: %d %s", path, rec.Code, rec.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	if st := get("/api/v1/status", nil); st["version"] == nil || st["commitTag"] == nil {
		t.Fatalf("status lacks version fields: %v", st)
	}
	if pub := get("/api/v1/settings/public", nil); pub["initialized"] != true || pub["mediaServerType"] != float64(4) {
		t.Fatalf("public settings: %v", pub)
	}
	if rec := doJSON(h, http.MethodGet, "/api/v1/settings/main", nil, nil, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous settings/main: %d", rec.Code)
	}

	cookie := sessionCookie(t, login(t, h, "owner@example.test", "correct-horse-battery"))
	if me := get("/api/v1/auth/me", cookie); me["email"] != "owner@example.test" || me["userType"] != float64(2) {
		t.Fatalf("auth/me: %v", me)
	}
	if list := get("/api/v1/user", cookie); list["pageInfo"] == nil {
		t.Fatalf("user list: %v", list)
	}
	if main := get("/api/v1/settings/main", cookie); main["applicationTitle"] != "Castrarium" {
		t.Fatalf("settings/main: %v", main)
	}
}

func TestHostSettings(t *testing.T) {
	h, _ := newTestServer(t)
	cookie := sessionCookie(t, login(t, h, "owner@example.test", "correct-horse-battery"))

	put := func(body map[string]any) (int, map[string]any) {
		rec := doJSON(h, http.MethodPut, "/api/v1/settings/host", body, cookie, nil)
		var out map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}
	proxy := map[string]any{
		"proxyEnabled": true, "proxyHostname": "proxy.example.test", "proxyPort": 3128,
		"proxyUsername": "u", "proxyPassword": "p-secret",
	}
	code, out := put(proxy)
	if code != http.StatusOK || out["hasProxyPassword"] != true || out["proxyPassword"] != nil {
		t.Fatalf("save: %d %v", code, out)
	}
	delete(proxy, "proxyPassword")
	if _, out := put(proxy); out["hasProxyPassword"] != true {
		t.Fatalf("blank password should keep the stored one: %v", out)
	}
	proxy["proxyHostname"] = "other.example.test"
	if _, out := put(proxy); out["hasProxyPassword"] != false {
		t.Fatalf("password must not follow a new proxy host: %v", out)
	}
	if code, _ := put(map[string]any{"port": 0}); code != http.StatusBadRequest {
		t.Fatalf("bad port: %d, want 400", code)
	}
}
