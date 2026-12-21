// Package testutil provides throwaway infrastructure for integration tests:
// a fresh, fully migrated Postgres database per test and an in-process Redis.
//
// Database tests are opt-in: set CASTRARIUM_TEST_DATABASE_URL to a Postgres
// DSN whose user may CREATE DATABASE (CI and `scripts/test.sh` do). Without
// it the tests are skipped, so a plain `go test ./...` stays dependency-free.
package testutil

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/Fouchger/Castrarium/internal/db"
)

// EnvDatabaseURL names the environment variable holding the admin DSN.
const EnvDatabaseURL = "CASTRARIUM_TEST_DATABASE_URL"

// Pool returns a pool on a brand-new database with every migration applied.
// The database is dropped when the test ends.
func Pool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	adminDSN := os.Getenv(EnvDatabaseURL)
	if adminDSN == "" {
		t.Skipf("%s not set; skipping database integration test", EnvDatabaseURL)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	var suffix [6]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatal(err)
	}
	name := "castrarium_test_" + hex.EncodeToString(suffix[:])

	admin, err := pgx.Connect(ctx, adminDSN)
	if err != nil {
		t.Fatalf("connecting to test database server: %v", err)
	}
	if _, err := admin.Exec(ctx, `CREATE DATABASE `+pgx.Identifier{name}.Sanitize()); err != nil {
		_ = admin.Close(ctx)
		t.Fatalf("creating test database: %v", err)
	}

	cfg, err := pgxpool.ParseConfig(adminDSN)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.Database = name
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("opening test database: %v", err)
	}
	t.Cleanup(func() {
		pool.Close()
		bg, c := context.WithTimeout(context.Background(), 30*time.Second)
		defer c()
		_, _ = admin.Exec(bg, `DROP DATABASE IF EXISTS `+pgx.Identifier{name}.Sanitize()+` WITH (FORCE)`)
		_ = admin.Close(bg)
	})

	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrating test database: %v", err)
	}
	return pool
}

// Redis returns a client backed by an in-process miniredis server.
func Redis(t *testing.T) *redis.Client {
	t.Helper()
	mr := miniredis.RunT(t)
	c := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = c.Close() })
	return c
}
