package store

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// ArticleState is per-user read/star flags.
type ArticleState struct {
	UserID    uuid.UUID
	ItemID    int64
	Read      bool
	Starred   bool
	UpdatedAt time.Time
}

// UpsertArticleState sets read and/or starred for (user, item). Nil pointers leave that field unchanged on update; on insert defaults apply then overrides.
func (s *Store) UpsertArticleState(ctx context.Context, userID uuid.UUID, itemID int64, read, starred *bool) (*ArticleState, error) {
	// Load existing defaults
	curRead, curStar := false, false
	_ = s.pool.QueryRow(ctx, `SELECT read, starred FROM article_states WHERE user_id = $1 AND item_id = $2`, userID, itemID).Scan(&curRead, &curStar)
	if read != nil {
		curRead = *read
	}
	if starred != nil {
		curStar = *starred
	}
	var st ArticleState
	err := s.pool.QueryRow(ctx, `
INSERT INTO article_states (user_id, item_id, read, starred, updated_at)
VALUES ($1,$2,$3,$4, NOW())
ON CONFLICT (user_id, item_id) DO UPDATE SET
  read = EXCLUDED.read,
  starred = EXCLUDED.starred,
  updated_at = NOW()
RETURNING user_id, item_id, read, starred, updated_at
`, userID, itemID, curRead, curStar).Scan(&st.UserID, &st.ItemID, &st.Read, &st.Starred, &st.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &st, nil
}
