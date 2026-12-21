package config

import (
	"os"
	"path/filepath"
	"testing"
)

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"CASTRARIUM_ENV", "HTTP_ADDR", "DATABASE_URL", "DATABASE_URL_FILE",
		"REDIS_ADDR", "REDIS_PASSWORD", "REDIS_PASSWORD_FILE", "TMDB_API_KEY", "TMDB_API_KEY_FILE", "WORKER_CONCURRENCY", "TRUSTED_PROXIES"} {
		t.Setenv(k, "")
	}
}

func TestLoadDevDefaults(t *testing.T) {
	clearEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != ":6970" || cfg.DatabaseURL != DevDatabaseURL {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestProductionRefusesDefaults(t *testing.T) {
	good := "postgres://castrarium:s3cr3t-9f8e7d@db:5432/castrarium?sslmode=disable"
	cases := []struct {
		name, dbURL, redisPW string
		wantErr              bool
	}{
		{"unset db", "", "pw-9f8e7d", true},
		{"default db password", "postgres://castrarium:castrarium@db:5432/x", "pw-9f8e7d", true},
		{"no db password", "postgres://castrarium@db:5432/x", "pw-9f8e7d", true},
		{"no redis password", good, "", true},
		{"weak redis password", good, "changeme", true},
		{"all good", good, "pw-9f8e7d", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			clearEnv(t)
			t.Setenv("CASTRARIUM_ENV", "production")
			t.Setenv("DATABASE_URL", c.dbURL)
			t.Setenv("REDIS_PASSWORD", c.redisPW)
			_, err := Load()
			if (err != nil) != c.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, c.wantErr)
			}
		})
	}
}

func TestSecretFromFile(t *testing.T) {
	clearEnv(t)
	p := filepath.Join(t.TempDir(), "redis")
	if err := os.WriteFile(p, []byte("from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("REDIS_PASSWORD_FILE", p)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.RedisPassword != "from-file" {
		t.Fatalf("got %q", cfg.RedisPassword)
	}

	t.Setenv("REDIS_PASSWORD", "also-set")
	if _, err := Load(); err == nil {
		t.Fatal("expected error when both value and _FILE are set")
	}
}

func TestTrustedProxies(t *testing.T) {
	clearEnv(t)
	t.Setenv("TRUSTED_PROXIES", "10.0.0.0/8, 192.0.2.5")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.TrustedProxies) != 2 {
		t.Fatalf("got %d nets", len(cfg.TrustedProxies))
	}
	t.Setenv("TRUSTED_PROXIES", "nonsense")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for invalid TRUSTED_PROXIES")
	}
}
