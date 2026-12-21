package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func newRedis(t *testing.T) *redis.Client {
	t.Helper()
	mr := miniredis.RunT(t)
	return redis.NewClient(&redis.Options{Addr: mr.Addr()})
}

func TestSessionCreateSecureFlagAndRevoke(t *testing.T) {
	ctx := context.Background()
	store := NewSessionStore(newRedis(t))

	mk := func(proto string) (*httptest.ResponseRecorder, *http.Request) {
		req := httptest.NewRequest("POST", "/", nil)
		if proto != "" {
			req.Header.Set("X-Forwarded-Proto", proto)
		}
		w := httptest.NewRecorder()
		if err := store.Create(ctx, w, req, "u1"); err != nil {
			t.Fatal(err)
		}
		return w, req
	}

	w1, _ := mk("https")
	if c := w1.Result().Cookies()[0]; !c.Secure || !c.HttpOnly {
		t.Fatalf("expected Secure+HttpOnly cookie behind https, got %+v", c)
	}
	w2, _ := mk("")
	if c := w2.Result().Cookies()[0]; c.Secure {
		t.Fatal("cookie must not be Secure over plain http")
	}

	reqFor := func(w *httptest.ResponseRecorder) *http.Request {
		r := httptest.NewRequest("GET", "/", nil)
		r.AddCookie(w.Result().Cookies()[0])
		return r
	}
	r1, r2 := reqFor(w1), reqFor(w2)
	if store.UserID(r1) != "u1" || store.UserID(r2) != "u1" {
		t.Fatal("sessions should resolve to u1")
	}

	// Revoke everything except r1's session.
	if err := store.RevokeUser(ctx, "u1", r1); err != nil {
		t.Fatal(err)
	}
	if store.UserID(r1) != "u1" {
		t.Fatal("kept session was revoked")
	}
	if store.UserID(r2) != "" {
		t.Fatal("other session survived revoke")
	}

	// Revoke all.
	if err := store.RevokeUser(ctx, "u1", nil); err != nil {
		t.Fatal(err)
	}
	if store.UserID(r1) != "" {
		t.Fatal("session survived revoke-all")
	}
}

func TestRateLimiter(t *testing.T) {
	ctx := context.Background()
	l := NewRateLimiter(newRedis(t))
	for i := 0; i < 3; i++ {
		if ok, _ := l.Hit(ctx, "k", 3, time.Minute); !ok {
			t.Fatalf("hit %d should be allowed", i+1)
		}
	}
	if ok, wait := l.Hit(ctx, "k", 3, time.Minute); ok || wait <= 0 {
		t.Fatalf("4th hit should be blocked with a wait, got ok=%v wait=%v", ok, wait)
	}
	if blocked, _ := l.Blocked(ctx, "k", 3); !blocked {
		t.Fatal("Blocked should report true at the limit")
	}
	l.Reset(ctx, "k")
	if blocked, _ := l.Blocked(ctx, "k", 3); blocked {
		t.Fatal("Reset should clear the counter")
	}
}

func TestCheckPasswordConstantTime(t *testing.T) {
	h, err := HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPasswordConstantTime(&h, "correct horse") {
		t.Fatal("correct password rejected")
	}
	if CheckPasswordConstantTime(&h, "wrong") {
		t.Fatal("wrong password accepted")
	}
	if CheckPasswordConstantTime(nil, "anything") {
		t.Fatal("nil hash must never authenticate")
	}
}
