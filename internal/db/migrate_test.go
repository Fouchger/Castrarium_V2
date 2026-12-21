package db

import "testing"

func TestMigrationsAreOrderedAndUnique(t *testing.T) {
	migs, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	if len(migs) == 0 || migs[0].version != 1 {
		t.Fatalf("expected a version-1 baseline, got %+v", migs)
	}
	for i := 1; i < len(migs); i++ {
		if migs[i].version <= migs[i-1].version {
			t.Fatalf("migrations out of order at %d", i)
		}
	}
	if v, err := LatestVersion(); err != nil || v != migs[len(migs)-1].version {
		t.Fatalf("LatestVersion=%d err=%v", v, err)
	}
}
