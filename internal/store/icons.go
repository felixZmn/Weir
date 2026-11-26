package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// FeedIcon is the shared picture for one feed id.
type FeedIcon struct {
	FeedID        string
	Content       []byte
	MediaType     string
	SourceKind    string
	SourceURL     string
	ContentSHA256 string
	WebsiteURL    string
	Candidates    []byte
}

// SaveFeedIcon upserts the replay list and website. Content columns are
// replaced only when the new hash differs. A null picture keeps stored bytes.
func (s *Store) SaveFeedIcon(ctx context.Context, row FeedIcon) error {
	if err := validIcon(row); err != nil {
		return err
	}
	candidates := row.Candidates
	if len(candidates) == 0 {
		candidates = []byte("[]")
	}
	content := row.Content
	if len(content) == 0 {
		content = nil
	}
	_, err := s.pool.Exec(ctx, `
INSERT INTO feed_icons (
    feed_id, content, media_type, source_kind, source_url, content_sha256, website_url, candidates, updated_at
) VALUES (
    $1, $2, NULLIF($3, ''), NULLIF($4, ''), NULLIF($5, ''), NULLIF($6, ''), NULLIF($7, ''), $8::jsonb, NOW()
)
ON CONFLICT (feed_id) DO UPDATE SET
    website_url = EXCLUDED.website_url,
    candidates = EXCLUDED.candidates,
    updated_at = NOW(),
    content = CASE
        WHEN EXCLUDED.content IS NULL THEN feed_icons.content
        WHEN feed_icons.content_sha256 IS NOT DISTINCT FROM EXCLUDED.content_sha256 THEN feed_icons.content
        ELSE EXCLUDED.content
    END,
    media_type = CASE
        WHEN EXCLUDED.content IS NULL THEN feed_icons.media_type
        WHEN feed_icons.content_sha256 IS NOT DISTINCT FROM EXCLUDED.content_sha256 THEN feed_icons.media_type
        ELSE EXCLUDED.media_type
    END,
    source_kind = CASE
        WHEN EXCLUDED.content IS NULL THEN feed_icons.source_kind
        WHEN feed_icons.content_sha256 IS NOT DISTINCT FROM EXCLUDED.content_sha256 THEN feed_icons.source_kind
        ELSE EXCLUDED.source_kind
    END,
    source_url = CASE
        WHEN EXCLUDED.content IS NULL THEN feed_icons.source_url
        WHEN feed_icons.content_sha256 IS NOT DISTINCT FROM EXCLUDED.content_sha256 THEN feed_icons.source_url
        ELSE EXCLUDED.source_url
    END,
    content_sha256 = CASE
        WHEN EXCLUDED.content IS NULL THEN feed_icons.content_sha256
        WHEN feed_icons.content_sha256 IS NOT DISTINCT FROM EXCLUDED.content_sha256 THEN feed_icons.content_sha256
        ELSE EXCLUDED.content_sha256
    END
`, row.FeedID, content, row.MediaType, row.SourceKind, row.SourceURL, row.ContentSHA256, row.WebsiteURL, candidates)
	return err
}

func validIcon(row FeedIcon) error {
	has := len(row.Content) > 0
	meta := row.MediaType != "" && row.SourceKind != "" && row.ContentSHA256 != ""
	if has != meta {
		return errors.New("icon content fields must be all set or all empty")
	}
	if len(row.Content) > 1_000_000 {
		return errors.New("icon content is too large")
	}
	return nil
}

// GetFeedIcon returns nil when the feed has no row.
func (s *Store) GetFeedIcon(ctx context.Context, feedID string) (*FeedIcon, error) {
	var row FeedIcon
	err := s.pool.QueryRow(ctx, `
SELECT feed_id, content, COALESCE(media_type, ''), COALESCE(source_kind, ''),
       COALESCE(source_url, ''), COALESCE(content_sha256, ''), COALESCE(website_url, ''),
       candidates
FROM feed_icons WHERE feed_id = $1
`, feedID).Scan(&row.FeedID, &row.Content, &row.MediaType, &row.SourceKind, &row.SourceURL, &row.ContentSHA256, &row.WebsiteURL, &row.Candidates)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// IconHash returns the lowercase hex when a picture is stored.
func (s *Store) IconHash(ctx context.Context, feedID string) (string, error) {
	var hash *string
	err := s.pool.QueryRow(ctx, `
SELECT content_sha256 FROM feed_icons WHERE feed_id = $1 AND content IS NOT NULL
`, feedID).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if hash == nil {
		return "", nil
	}
	return *hash, nil
}

// IconHashes returns hashes for the feed ids that have a picture.
func (s *Store) IconHashes(ctx context.Context, feedIDs []string) (map[string]string, error) {
	out := map[string]string{}
	if len(feedIDs) == 0 {
		return out, nil
	}
	rows, err := s.pool.Query(ctx, `
SELECT feed_id, content_sha256 FROM feed_icons
WHERE feed_id = ANY($1::text[]) AND content IS NOT NULL AND content_sha256 IS NOT NULL
`, feedIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, hash string
		if err := rows.Scan(&id, &hash); err != nil {
			return nil, err
		}
		out[id] = hash
	}
	return out, rows.Err()
}

// DeleteFeedIcon removes the picture for a feed. A missing row is success.
func (s *Store) DeleteFeedIcon(ctx context.Context, feedID string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM feed_icons WHERE feed_id = $1`, feedID)
	return err
}

// UserFollowsFeed reports whether this user has a subscription for the feed name.
func (s *Store) UserFollowsFeed(ctx context.Context, userID uuid.UUID, feedName string) (bool, error) {
	var n int
	err := s.pool.QueryRow(ctx, `
SELECT COUNT(*) FROM subscriptions WHERE user_id = $1 AND feed_name = $2
`, userID, feedName).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}
