// Package user holds the User entity and its Postgres queries. Modeled on
// Seerr's server/entity/User.ts (MIT) - email identity, optional local
// password, optional Plex identity - trimmed to what Phase 2's login flow
// actually needs; profile fields (quota, settings, etc.) land with the
// Profile issue.
package user

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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
	CreatedAt    time.Time
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

const selectColumns = `id, email, display_name, password_hash, plex_id, plex_username, plex_token, avatar, is_admin, created_at`

func scanUser(row pgx.Row) (*User, error) {
	var u User
	if err := row.Scan(&u.ID, &u.Email, &u.DisplayName, &u.PasswordHash, &u.PlexID, &u.PlexUsername, &u.PlexToken, &u.Avatar, &u.IsAdmin, &u.CreatedAt); err != nil {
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
		INSERT INTO users (id, email, display_name, password_hash, plex_id, plex_username, plex_token, avatar, is_admin)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		u.ID, u.Email, u.DisplayName, u.PasswordHash, u.PlexID, u.PlexUsername, u.PlexToken, u.Avatar, u.IsAdmin)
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
