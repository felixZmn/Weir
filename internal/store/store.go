package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Item is a durable feed entry.
type Item struct {
	FeedID      string
	ItemKey     string
	Title       string
	Link        string
	PublishedAt *time.Time
	ContentHTML string
	RawGUID     string
}

// Store persists items in PostgreSQL.
type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// UpsertItems inserts or updates items. changed is true when any row is new
// or its title, link, published instant (UTC, truncated to one second), or
// content_html differs from the stored row. last_seen_at advances either way.
func (s *Store) UpsertItems(ctx context.Context, items []Item) (bool, error) {
	changed := false
	for _, it := range items {
		var title, link, content string
		var published *time.Time
		err := s.pool.QueryRow(ctx, `
SELECT COALESCE(title, ''), COALESCE(link, ''), published_at, COALESCE(content_html, '')
FROM items WHERE feed_id = $1 AND item_key = $2
`, it.FeedID, it.ItemKey).Scan(&title, &link, &published, &content)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			changed = true
		case err != nil:
			return false, err
		default:
			if title != it.Title || link != it.Link || content != it.ContentHTML || !sameInstant(published, it.PublishedAt) {
				changed = true
			}
		}
		_, err = s.pool.Exec(ctx, `
INSERT INTO items (feed_id, item_key, title, link, published_at, content_html, raw_guid, first_seen_at, last_seen_at, updated_at)
VALUES ($1,$2,$3,$4,$5,$6,$7, NOW(), NOW(), NOW())
ON CONFLICT (feed_id, item_key) DO UPDATE SET
  title = EXCLUDED.title,
  link = EXCLUDED.link,
  published_at = EXCLUDED.published_at,
  content_html = EXCLUDED.content_html,
  raw_guid = EXCLUDED.raw_guid,
  last_seen_at = NOW(),
  updated_at = NOW()
`, it.FeedID, it.ItemKey, it.Title, it.Link, it.PublishedAt, it.ContentHTML, it.RawGUID)
		if err != nil {
			return false, err
		}
	}
	return changed, nil
}

func sameInstant(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.UTC().Truncate(time.Second).Equal(b.UTC().Truncate(time.Second))
}

// CountByFeed returns cumulative stored rows for a feed.
func (s *Store) CountByFeed(ctx context.Context, feedID string) (int64, error) {
	var n int64
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM items WHERE feed_id = $1`, feedID).Scan(&n)
	return n, err
}

// DeleteByFeed removes all items for a feed (Feed GC).
func (s *Store) DeleteByFeed(ctx context.Context, feedID string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM items WHERE feed_id = $1`, feedID)
	return err
}
