package user_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/Fouchger/Castrarium/internal/testutil"
	"github.com/Fouchger/Castrarium/internal/user"
)

func TestCreateOwnerOnlyOnce(t *testing.T) {
	repo := user.NewRepository(testutil.Pool(t))
	ctx := context.Background()

	first := &user.User{Email: "a@example.test", DisplayName: "A", IsAdmin: true, Permissions: 2}
	if err := repo.CreateOwner(ctx, first); err != nil {
		t.Fatalf("first owner: %v", err)
	}
	second := &user.User{Email: "b@example.test", DisplayName: "B", IsAdmin: true, Permissions: 2}
	if err := repo.CreateOwner(ctx, second); !errors.Is(err, user.ErrOwnerExists) {
		t.Fatalf("second owner: got %v, want ErrOwnerExists", err)
	}
}

// Concurrent bootstraps must produce exactly one owner (the unique partial
// index plus INSERT ... WHERE NOT EXISTS make the race impossible).
func TestCreateOwnerConcurrent(t *testing.T) {
	repo := user.NewRepository(testutil.Pool(t))
	ctx := context.Background()

	const n = 8
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = repo.CreateOwner(ctx, &user.User{
				Email: string(rune('a'+i)) + "@example.test", DisplayName: "U", IsAdmin: true, Permissions: 2,
			})
		}(i)
	}
	wg.Wait()

	wins := 0
	for _, err := range errs {
		switch {
		case err == nil:
			wins++
		case errors.Is(err, user.ErrOwnerExists):
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if wins != 1 {
		t.Fatalf("%d bootstraps succeeded, want exactly 1", wins)
	}
	if c, err := repo.Count(ctx); err != nil || c != 1 {
		t.Fatalf("Count=%d err=%v, want 1", c, err)
	}
}

func TestEmailUniqueAndQuotas(t *testing.T) {
	repo := user.NewRepository(testutil.Pool(t))
	ctx := context.Background()

	u := &user.User{Email: "q@example.test", DisplayName: "Q", Permissions: 32}
	if err := repo.Create(ctx, u); err != nil {
		t.Fatal(err)
	}
	dup := &user.User{Email: "q@example.test", DisplayName: "Dup", Permissions: 32}
	if err := repo.Create(ctx, dup); err == nil {
		t.Fatal("duplicate email accepted")
	}

	lim, days := 5, 7
	if err := repo.UpdateQuotas(ctx, u.ID, &lim, &days, nil, nil); err != nil {
		t.Fatal(err)
	}
	got, err := repo.GetByID(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.MovieQuotaLimit == nil || *got.MovieQuotaLimit != 5 || got.TVQuotaLimit != nil {
		t.Fatalf("quotas not round-tripped: %+v", got)
	}
}
