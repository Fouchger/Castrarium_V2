package jellyfin

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func fakeServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/Users/AuthenticateByName", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["Username"] != "alice" || body["Pw"] != "secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Header.Get("X-Emby-Authorization") == "" {
			t.Error("missing X-Emby-Authorization")
		}
		_, _ = w.Write([]byte(`{"User":{"Id":"u1","Name":"alice","Policy":{"IsAdministrator":true},"PrimaryImageTag":"abc"},"AccessToken":"tok"}`))
	})
	mux.HandleFunc("/Users", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Emby-Token") != "key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`[{"Id":"u1","Name":"alice","Policy":{"IsAdministrator":true}},{"Id":"u2","Name":"bob","Policy":{}}]`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestAuthenticate(t *testing.T) {
	srv := fakeServer(t)
	c, err := New(srv.URL, "key", "dev1")
	if err != nil {
		t.Fatal(err)
	}
	u, err := c.Authenticate(context.Background(), "alice", "secret")
	if err != nil || u.ID != "u1" || !u.IsAdmin || u.PrimaryImage == "" {
		t.Fatalf("unexpected result %+v err=%v", u, err)
	}
	if _, err := c.Authenticate(context.Background(), "alice", "wrong"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("want ErrInvalidCredentials, got %v", err)
	}
}

func TestListUsers(t *testing.T) {
	srv := fakeServer(t)
	c, _ := New(srv.URL, "key", "dev1")
	users, err := c.ListUsers(context.Background())
	if err != nil || len(users) != 2 || users[1].Name != "bob" {
		t.Fatalf("unexpected %+v err=%v", users, err)
	}
	noKey, _ := New(srv.URL, "", "dev1")
	if _, err := noKey.ListUsers(context.Background()); err == nil {
		t.Fatal("expected error without an API key")
	}
}

func TestNewRejectsBadURL(t *testing.T) {
	for _, bad := range []string{"", "ftp://x", "not a url", "http://"} {
		if _, err := New(bad, "", "d"); err == nil {
			t.Errorf("New(%q) should fail", bad)
		}
	}
}
