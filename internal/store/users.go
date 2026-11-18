package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// User is a provisioned OIDC subject.
type User struct {
	ID        uuid.UUID
	OIDCSub   string
	Email     *string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// UpsertByOIDCSub inserts a user on first login or returns the existing row.
// When email is non-nil and non-empty, it is stored/updated.
func (s *Store) UpsertByOIDCSub(ctx context.Context, sub string, email *string) (*User, error) {
	id := uuid.New()
	var u User
	err := s.pool.QueryRow(ctx, `
INSERT INTO users (id, oidc_sub, email, created_at, updated_at)
VALUES ($1, $2, NULLIF($3, ''), NOW(), NOW())
ON CONFLICT (oidc_sub) DO UPDATE SET
  email = COALESCE(NULLIF(EXCLUDED.email, ''), users.email),
  updated_at = NOW()
RETURNING id, oidc_sub, email, created_at, updated_at
`, id, sub, deref(email)).Scan(&u.ID, &u.OIDCSub, &u.Email, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// GetByOIDCSub loads a user by subject claim.
func (s *Store) GetByOIDCSub(ctx context.Context, sub string) (*User, error) {
	var u User
	err := s.pool.QueryRow(ctx, `
SELECT id, oidc_sub, email, created_at, updated_at FROM users WHERE oidc_sub = $1
`, sub).Scan(&u.ID, &u.OIDCSub, &u.Email, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// GetUserByID loads a user by primary key.
func (s *Store) GetUserByID(ctx context.Context, id uuid.UUID) (*User, error) {
	var u User
	err := s.pool.QueryRow(ctx, `
SELECT id, oidc_sub, email, created_at, updated_at FROM users WHERE id = $1
`, id).Scan(&u.ID, &u.OIDCSub, &u.Email, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// GetByEmail loads a user by case-insensitive email match (FR-002a).
func (s *Store) GetByEmail(ctx context.Context, email string) (*User, error) {
	email = strings.TrimSpace(email)
	if email == "" {
		return nil, nil
	}
	var u User
	err := s.pool.QueryRow(ctx, `
SELECT id, oidc_sub, email, created_at, updated_at FROM users
WHERE email IS NOT NULL AND LOWER(email) = LOWER($1)
LIMIT 1
`, email).Scan(&u.ID, &u.OIDCSub, &u.Email, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
