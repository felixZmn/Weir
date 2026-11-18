package store

import (
	"context"
	"time"

	"github.com/felix/weir/internal/urlhash"
	"github.com/google/uuid"
)

// UnreadCountRow is a per-subscription unread tally for greader unread-count.
type UnreadCountRow struct {
	URL              string
	Count            int64
	NewestPublished  *time.Time
}

// CountUnreadForUser returns unread item count across current subscriptions.
func (s *Store) CountUnreadForUser(ctx context.Context, userID uuid.UUID) (int64, error) {
	rows, err := s.ListUnreadCountsForUser(ctx, userID)
	if err != nil {
		return 0, err
	}
	var n int64
	for _, r := range rows {
		n += r.Count
	}
	return n, nil
}

// ListUnreadCountsForUser returns per-subscription unread counts (FeedMe syncs by feed).
func (s *Store) ListUnreadCountsForUser(ctx context.Context, userID uuid.UUID) ([]UnreadCountRow, error) {
	rows, err := s.pool.Query(ctx, `
SELECT s.url,
       COUNT(i.id) AS cnt,
       MAX(i.published_at) AS newest
FROM subscriptions s
LEFT JOIN items i ON (
  i.feed_id = s.feed_name
  OR i.feed_id LIKE '%/' || s.feed_name
  OR i.feed_id = s.normalized_url
)
LEFT JOIN article_states a ON a.item_id = i.id AND a.user_id = s.user_id
WHERE s.user_id = $1
  AND i.id IS NOT NULL
  AND COALESCE(a.read, FALSE) = FALSE
GROUP BY s.url
ORDER BY s.url
`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []UnreadCountRow
	for rows.Next() {
		var r UnreadCountRow
		if err := rows.Scan(&r.URL, &r.Count, &r.NewestPublished); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// UserCanAccessItem reports whether the user currently subscribes to the item's feed.
func (s *Store) UserCanAccessItem(ctx context.Context, userID uuid.UUID, itemID int64) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, `
SELECT EXISTS(
  SELECT 1 FROM items i
  INNER JOIN subscriptions s ON (
    s.user_id = $1 AND (
      i.feed_id = s.feed_name
      OR i.feed_id LIKE '%/' || s.feed_name
      OR i.feed_id = s.normalized_url
    )
  )
  WHERE i.id = $2
)
`, userID, itemID).Scan(&ok)
	return ok, err
}

// GetSubscriptionByUserFeedURL finds subscription by feed stream URL (exact or normalized).
func (s *Store) GetSubscriptionByUserFeedURL(ctx context.Context, userID uuid.UUID, feedURL string) (*Subscription, error) {
	norm, err := urlhash.Normalize(feedURL)
	if err == nil {
		sub, err := s.GetSubscriptionByUserURL(ctx, userID, norm)
		if err != nil || sub != nil {
			return sub, err
		}
	}
	row := s.pool.QueryRow(ctx, `
SELECT `+subscriptionCols+`
FROM subscriptions WHERE user_id = $1 AND url = $2
`, userID, feedURL)
	sub, err := scanSubscription(row)
	if err != nil {
		return nil, nil
	}
	return sub, nil
}
