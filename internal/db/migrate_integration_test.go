package db_test

import (
	"context"
	"testing"

	"github.com/Fouchger/Castrarium/internal/db"
	"github.com/Fouchger/Castrarium/internal/testutil"
)

// Pool() already ran Migrate once; running it again must be a no-op, and
// every shipped migration must be recorded exactly once.
func TestMigrateIsIdempotent(t *testing.T) {
	pool := testutil.Pool(t)
	ctx := context.Background()

	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("second Migrate: %v", err)
	}
	latest, err := db.LatestVersion()
	if err != nil {
		t.Fatal(err)
	}
	var n, max int
	if err := pool.QueryRow(ctx, `SELECT count(*), max(version) FROM schema_migrations`).Scan(&n, &max); err != nil {
		t.Fatal(err)
	}
	if max != latest || n != latest {
		t.Fatalf("schema_migrations has %d rows, max %d; want %d each", n, max, latest)
	}
}
