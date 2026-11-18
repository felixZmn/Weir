package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/felix/weir/internal/secrethash"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// SyncCredentialMeta is list/get metadata (never includes plaintext secret).
type SyncCredentialMeta struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Label     *string
	Prefix    *string
	CreatedAt time.Time
	RevokedAt *time.Time
}

// CreateSyncCredential stores a hash-only credential and returns metadata plus plaintext once.
func (s *Store) CreateSyncCredential(ctx context.Context, userID uuid.UUID, label *string, plaintext string) (*SyncCredentialMeta, error) {
	hash, err := secrethash.Hash(plaintext)
	if err != nil {
		return nil, err
	}
	prefix := secrethash.Prefix(plaintext)
	var lbl *string
	if label != nil {
		t := strings.TrimSpace(*label)
		if t != "" {
			lbl = &t
		}
	}
	id := uuid.New()
	var m SyncCredentialMeta
	err = s.pool.QueryRow(ctx, `
INSERT INTO sync_credentials (id, user_id, label, secret_hash, prefix, created_at)
VALUES ($1,$2,$3,$4,$5,NOW())
RETURNING id, user_id, label, prefix, created_at, revoked_at
`, id, userID, lbl, hash, prefix).Scan(&m.ID, &m.UserID, &m.Label, &m.Prefix, &m.CreatedAt, &m.RevokedAt)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// ListSyncCredentialsByUser returns metadata only.
func (s *Store) ListSyncCredentialsByUser(ctx context.Context, userID uuid.UUID) ([]SyncCredentialMeta, error) {
	rows, err := s.pool.Query(ctx, `
SELECT id, user_id, label, prefix, created_at, revoked_at
FROM sync_credentials WHERE user_id = $1 ORDER BY created_at ASC
`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SyncCredentialMeta
	for rows.Next() {
		var m SyncCredentialMeta
		if err := rows.Scan(&m.ID, &m.UserID, &m.Label, &m.Prefix, &m.CreatedAt, &m.RevokedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// GetSyncCredentialMeta returns metadata for an owned credential.
func (s *Store) GetSyncCredentialMeta(ctx context.Context, userID, id uuid.UUID) (*SyncCredentialMeta, error) {
	var m SyncCredentialMeta
	err := s.pool.QueryRow(ctx, `
SELECT id, user_id, label, prefix, created_at, revoked_at
FROM sync_credentials WHERE id = $1 AND user_id = $2
`, id, userID).Scan(&m.ID, &m.UserID, &m.Label, &m.Prefix, &m.CreatedAt, &m.RevokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// VerifySecretForUser finds an active credential matching plaintext for userID.
func (s *Store) VerifySecretForUser(ctx context.Context, userID uuid.UUID, plaintext string) (credentialID uuid.UUID, ok bool, err error) {
	rows, err := s.pool.Query(ctx, `
SELECT id, secret_hash FROM sync_credentials
WHERE user_id = $1 AND revoked_at IS NULL
`, userID)
	if err != nil {
		return uuid.Nil, false, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var hash []byte
		if err := rows.Scan(&id, &hash); err != nil {
			return uuid.Nil, false, err
		}
		if secrethash.Verify(plaintext, hash) {
			return id, true, nil
		}
	}
	return uuid.Nil, false, rows.Err()
}

// RevokeSyncCredential sets revoked_at and cascades session/edit-token invalidation.
func (s *Store) RevokeSyncCredential(ctx context.Context, userID, id uuid.UUID) (bool, error) {
	tag, err := s.pool.Exec(ctx, `
UPDATE sync_credentials SET revoked_at = NOW()
WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL
`, id, userID)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		// Already revoked or missing — treat owned revoked as success for idempotent delete
		var exists bool
		err = s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM sync_credentials WHERE id=$1 AND user_id=$2)`, id, userID).Scan(&exists)
		if err != nil {
			return false, err
		}
		if !exists {
			return false, nil
		}
		_ = s.RevokeGreaderSessionsByCredential(ctx, id)
		return true, nil
	}
	if err := s.RevokeGreaderSessionsByCredential(ctx, id); err != nil {
		return true, err
	}
	return true, nil
}
