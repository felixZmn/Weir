package store

import (
	"context"
	"errors"
	"time"

	"github.com/felix/weir/internal/secrethash"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const greaderAuthTTL = 14 * 24 * time.Hour // 604800s

// GreaderSession is an Auth session row (plaintext Auth never stored).
type GreaderSession struct {
	ID           uuid.UUID
	UserID       uuid.UUID
	CredentialID uuid.UUID
	CreatedAt    time.Time
	ExpiresAt    time.Time
	RevokedAt    *time.Time
}

// CreateGreaderSession stores hash+prefix and returns plaintext Auth once.
func (s *Store) CreateGreaderSession(ctx context.Context, userID, credentialID uuid.UUID) (plaintextAuth string, sess *GreaderSession, err error) {
	auth, err := secrethash.RandomHex(20) // 40 hex chars (FreshRSS/SHA-1-length Auth material)
	if err != nil {
		return "", nil, err
	}
	hash, err := secrethash.Hash(auth)
	if err != nil {
		return "", nil, err
	}
	prefix := secrethash.Prefix(auth)
	id := uuid.New()
	expires := time.Now().UTC().Add(greaderAuthTTL)
	var out GreaderSession
	err = s.pool.QueryRow(ctx, `
INSERT INTO greader_sessions (id, user_id, credential_id, auth_token_hash, auth_token_prefix, created_at, expires_at)
VALUES ($1,$2,$3,$4,$5,NOW(),$6)
RETURNING id, user_id, credential_id, created_at, expires_at, revoked_at
`, id, userID, credentialID, hash, prefix, expires).Scan(
		&out.ID, &out.UserID, &out.CredentialID, &out.CreatedAt, &out.ExpiresAt, &out.RevokedAt,
	)
	if err != nil {
		return "", nil, err
	}
	return auth, &out, nil
}

// GetValidGreaderSessionByAuth finds a non-revoked, non-expired session for Auth.
func (s *Store) GetValidGreaderSessionByAuth(ctx context.Context, auth string) (*GreaderSession, error) {
	prefix := secrethash.Prefix(auth)
	rows, err := s.pool.Query(ctx, `
SELECT id, user_id, credential_id, auth_token_hash, created_at, expires_at, revoked_at
FROM greader_sessions
WHERE auth_token_prefix = $1 AND revoked_at IS NULL AND expires_at > NOW()
`, prefix)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var out GreaderSession
		var hash []byte
		if err := rows.Scan(&out.ID, &out.UserID, &out.CredentialID, &hash, &out.CreatedAt, &out.ExpiresAt, &out.RevokedAt); err != nil {
			return nil, err
		}
		// Parent credential must still be active
		var credRevoked *time.Time
		err := s.pool.QueryRow(ctx, `SELECT revoked_at FROM sync_credentials WHERE id = $1`, out.CredentialID).Scan(&credRevoked)
		if err != nil {
			continue
		}
		if credRevoked != nil {
			continue
		}
		if secrethash.Verify(auth, hash) {
			return &out, nil
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return nil, nil
}

// RevokeGreaderSessionsByCredential marks sessions revoked and deletes their edit tokens.
func (s *Store) RevokeGreaderSessionsByCredential(ctx context.Context, credentialID uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `
UPDATE greader_sessions SET revoked_at = NOW()
WHERE credential_id = $1 AND revoked_at IS NULL
`, credentialID)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
DELETE FROM greader_edit_tokens
WHERE session_id IN (SELECT id FROM greader_sessions WHERE credential_id = $1)
`, credentialID)
	return err
}

// GetGreaderSessionByID loads a session by id (any state).
func (s *Store) GetGreaderSessionByID(ctx context.Context, id uuid.UUID) (*GreaderSession, error) {
	var out GreaderSession
	err := s.pool.QueryRow(ctx, `
SELECT id, user_id, credential_id, created_at, expires_at, revoked_at
FROM greader_sessions WHERE id = $1
`, id).Scan(&out.ID, &out.UserID, &out.CredentialID, &out.CreatedAt, &out.ExpiresAt, &out.RevokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &out, nil
}
