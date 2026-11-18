package store

import (
	"context"
	"time"

	"github.com/felix/weir/internal/secrethash"
	"github.com/google/uuid"
)

const editTokenTTL = 30 * time.Minute

// CreateGreaderEditToken returns plaintext T once and stores its hash.
func (s *Store) CreateGreaderEditToken(ctx context.Context, userID, sessionID uuid.UUID) (plaintext string, err error) {
	tok, err := secrethash.RandomEditToken()
	if err != nil {
		return "", err
	}
	hash, err := secrethash.Hash(tok)
	if err != nil {
		return "", err
	}
	id := uuid.New()
	expires := time.Now().UTC().Add(editTokenTTL)
	_, err = s.pool.Exec(ctx, `
INSERT INTO greader_edit_tokens (id, user_id, session_id, token_hash, created_at, expires_at)
VALUES ($1,$2,$3,$4,NOW(),$5)
`, id, userID, sessionID, hash, expires)
	if err != nil {
		return "", err
	}
	return tok, nil
}

// ValidateGreaderEditToken checks T for user/session; returns true if valid.
func (s *Store) ValidateGreaderEditToken(ctx context.Context, userID, sessionID uuid.UUID, t string) (bool, error) {
	rows, err := s.pool.Query(ctx, `
SELECT token_hash FROM greader_edit_tokens
WHERE user_id = $1 AND session_id = $2 AND expires_at > NOW()
`, userID, sessionID)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var hash []byte
		if err := rows.Scan(&hash); err != nil {
			return false, err
		}
		if secrethash.Verify(t, hash) {
			return true, nil
		}
	}
	return false, rows.Err()
}
