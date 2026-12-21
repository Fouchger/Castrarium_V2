// Package user holds the User entity and its Postgres queries. Modeled on
// Seerr's server/entity/User.ts (MIT) - email identity, optional local
// password, optional Plex identity, plus the Permission bitmask and owner
// flag ported for the Profile/Users Management issues.
package user

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("user not found")

type User struct {
	ID           string
	Email        string
	DisplayName  string
	PasswordHash *string
	PlexID       *string
	PlexUsername *string
	PlexToken    *string
	Avatar       *string
	IsAdmin      bool
	Permissions  int64
	IsOwner      bool
	CreatedAt    time.Time

	// Per-user request quota overrides; nil means "use the global default"
	// from Settings > Users. Enforced once Requests exist (Phase 3).
	MovieQuotaLimit *int
	MovieQuotaDays  *int
	TVQuotaLimit    *int
	TVQuotaDays     *int

	JellyfinUserID   *string
	JellyfinUsername *string
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

const selectColumns = `id, email, display_name, password_hash, plex_id, plex_username, plex_token, avatar, is_admin, permissions, is_owner, created_at, movie_quota_limit, movie_quota_days, tv_quota_limit, tv_quota_days, jellyfin_user_id, jellyfin_username`

func scanUser(row pgx.Row) (*User, error) {
	var u User
	if err := row.Scan(&u.ID, &u.Email, &u.DisplayName, &u.PasswordHash, &u.PlexID, &u.PlexUsername, &u.PlexToken, &u.Avatar, &u.IsAdmin, &u.Permissions, &u.IsOwner, &u.CreatedAt,
		&u.MovieQuotaLimit, &u.MovieQuotaDays, &u.TVQuotaLimit, &u.TVQuotaDays, &u.JellyfinUserID, &u.JellyfinUsername); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (*User, error) {
	row := r.db.QueryRow(ctx, `SELECT `+selectColumns+` FROM users WHERE id = $1`, id)
	return scanUser(row)
}

func (r *Repository) GetByEmail(ctx context.Context, email string) (*User, error) {
	row := r.db.QueryRow(ctx, `SELECT `+selectColumns+` FROM users WHERE lower(email) = lower($1)`, email)
	return scanUser(row)
}

func (r *Repository) GetByPlexID(ctx context.Context, plexID string) (*User, error) {
	row := r.db.QueryRow(ctx, `SELECT `+selectColumns+` FROM users WHERE plex_id = $1`, plexID)
	return scanUser(row)
}

// GetOwner returns the instance's bootstrap owner, used to attribute
// requests authenticated via the Castrarium API key (X-Api-Key) rather
// than a session - see internal/api/middleware.go.
func (r *Repository) GetOwner(ctx context.Context) (*User, error) {
	row := r.db.QueryRow(ctx, `SELECT `+selectColumns+` FROM users WHERE is_owner = TRUE LIMIT 1`)
	return scanUser(row)
}

func (r *Repository) Count(ctx context.Context) (int, error) {
	var n int
	if err := r.db.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

// Create inserts a new user, generating its ID.
func (r *Repository) Create(ctx context.Context, u *User) error {
	u.ID = uuid.NewString()
	_, err := r.db.Exec(ctx, `
		INSERT INTO users (id, email, display_name, password_hash, plex_id, plex_username, plex_token, avatar, is_admin, permissions, is_owner, jellyfin_user_id, jellyfin_username)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
		u.ID, u.Email, u.DisplayName, u.PasswordHash, u.PlexID, u.PlexUsername, u.PlexToken, u.Avatar, u.IsAdmin, u.Permissions, u.IsOwner, u.JellyfinUserID, u.JellyfinUsername)
	return err
}

// UpdatePlexIdentity links or refreshes a user's Plex identity, e.g. when a
// previously-local user signs in with Plex for the first time.
func (r *Repository) UpdatePlexIdentity(ctx context.Context, id string, plexID, plexUsername, plexToken, avatar *string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users SET plex_id = $2, plex_username = $3, plex_token = $4, avatar = $5
		WHERE id = $1`,
		id, plexID, plexUsername, plexToken, avatar)
	return err
}

// ListOptions controls List's filtering, sorting and pagination.
type ListOptions struct {
	Query         string
	Sort          string // "created" | "displayname" | "" (id)
	SortDirection string // "ASC" | "DESC"
	Limit         int
	Offset        int
}

// List returns a page of users matching opts, and the total count matching
// opts.Query (ignoring Limit/Offset) for pagination.
func (r *Repository) List(ctx context.Context, opts ListOptions) ([]*User, int, error) {
	var where string
	var args []any
	if opts.Query != "" {
		where = `WHERE email ILIKE $1 OR display_name ILIKE $1 OR plex_username ILIKE $1`
		args = append(args, "%"+opts.Query+"%")
	}

	var total int
	countSQL := `SELECT count(*) FROM users ` + where
	if err := r.db.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	direction := "ASC"
	if strings.EqualFold(opts.SortDirection, "DESC") {
		direction = "DESC"
	}
	orderColumn := "id"
	switch opts.Sort {
	case "created":
		orderColumn = "created_at"
	case "displayname":
		orderColumn = "display_name"
	}

	limitArg := len(args) + 1
	offsetArg := len(args) + 2
	querySQL := fmt.Sprintf(`SELECT %s FROM users %s ORDER BY %s %s LIMIT $%d OFFSET $%d`,
		selectColumns, where, orderColumn, direction, limitArg, offsetArg)
	args = append(args, opts.Limit, opts.Offset)

	rows, err := r.db.Query(ctx, querySQL, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}
	return users, total, rows.Err()
}

// Update applies a partial update to the user named by id: only non-nil
// fields are set.
func (r *Repository) Update(ctx context.Context, id string, displayName *string, permissions *int64) error {
	return r.UpdateProfile(ctx, id, displayName, nil, permissions)
}

// UpdateProfile is Update plus an optional email change, split out so
// callers that never touch email (bulk permission edits, admin edits of
// another user) don't need to pass a nil they'd otherwise have to reason
// about.
func (r *Repository) UpdateProfile(ctx context.Context, id string, displayName, email *string, permissions *int64) error {
	if displayName != nil {
		if _, err := r.db.Exec(ctx, `UPDATE users SET display_name = $2 WHERE id = $1`, id, *displayName); err != nil {
			return err
		}
	}
	if email != nil {
		if _, err := r.db.Exec(ctx, `UPDATE users SET email = $2 WHERE id = $1`, id, *email); err != nil {
			return err
		}
	}
	if permissions != nil {
		if _, err := r.db.Exec(ctx, `UPDATE users SET permissions = $2 WHERE id = $1`, id, *permissions); err != nil {
			return err
		}
	}
	return nil
}

// UpdatePasswordHash sets a user's local password hash, e.g. after a
// password change or reset.
func (r *Repository) UpdatePasswordHash(ctx context.Context, id string, hash string) error {
	_, err := r.db.Exec(ctx, `UPDATE users SET password_hash = $2 WHERE id = $1`, id, hash)
	return err
}

// Delete removes a user outright.
func (r *Repository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	return err
}

// ErrOwnerExists is returned by CreateOwner when the instance already has
// users (i.e. someone else bootstrapped it first).
var ErrOwnerExists = errors.New("instance already has an owner")

// CreateOwner inserts the first user as the instance owner, atomically: the
// insert only happens if the users table is empty, and a unique partial
// index on is_owner (see db.Migrate) makes two concurrent bootstraps
// impossible - the loser gets ErrOwnerExists instead of a second owner.
func (r *Repository) CreateOwner(ctx context.Context, u *User) error {
	u.ID = uuid.NewString()
	u.IsOwner = true
	tag, err := r.db.Exec(ctx, `
		INSERT INTO users (id, email, display_name, password_hash, plex_id, plex_username, plex_token, avatar, is_admin, permissions, is_owner, jellyfin_user_id, jellyfin_username)
		SELECT $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
		WHERE NOT EXISTS (SELECT 1 FROM users)`,
		u.ID, u.Email, u.DisplayName, u.PasswordHash, u.PlexID, u.PlexUsername, u.PlexToken, u.Avatar, u.IsAdmin, u.Permissions, u.IsOwner, u.JellyfinUserID, u.JellyfinUsername)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrOwnerExists
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrOwnerExists
	}
	return nil
}

// GetByJellyfinID returns the user linked to a Jellyfin/Emby user id.
func (r *Repository) GetByJellyfinID(ctx context.Context, jellyfinID string) (*User, error) {
	row := r.db.QueryRow(ctx, `SELECT `+selectColumns+` FROM users WHERE jellyfin_user_id = $1`, jellyfinID)
	return scanUser(row)
}

// UpdateQuotas sets a user's per-user request quota overrides. A nil value
// clears that override so the global default applies again.
func (r *Repository) UpdateQuotas(ctx context.Context, id string, movieLimit, movieDays, tvLimit, tvDays *int) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users SET movie_quota_limit = $2, movie_quota_days = $3, tv_quota_limit = $4, tv_quota_days = $5
		WHERE id = $1`, id, movieLimit, movieDays, tvLimit, tvDays)
	return err
}

// UpdateJellyfinIdentity links or refreshes a user's Jellyfin/Emby identity.
func (r *Repository) UpdateJellyfinIdentity(ctx context.Context, id string, jellyfinID, jellyfinUsername *string) error {
	_, err := r.db.Exec(ctx, `UPDATE users SET jellyfin_user_id = $2, jellyfin_username = $3 WHERE id = $1`, id, jellyfinID, jellyfinUsername)
	return err
}
