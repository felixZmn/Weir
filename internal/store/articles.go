package store

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Article is a shared item with the caller's personal flags.
type Article struct {
	ID          int64
	FeedID      string
	Title       *string
	Link        *string
	PublishedAt *time.Time
	ContentHTML *string
	Read        bool
	Starred     bool
	IconHash    *string
}

// ListArticlesOpts controls filtering and pagination.
type ListArticlesOpts struct {
	UnreadOnly     bool
	StarredOnly    bool
	FeedName       string // when set, only items for this Feed CR name (exact or namespaced suffix)
	SubscriptionID *uuid.UUID
	FolderID       *uuid.UUID
	Query          string // trimmed substring match on title only; empty means no text filter
	Limit          int
	Cursor         string // opaque: base64("publishedUnixNano|id")
}

// ListArticlesForUser returns articles from the user's current subscriptions.
func (s *Store) ListArticlesForUser(ctx context.Context, userID uuid.UUID, opts ListArticlesOpts) ([]Article, string, error) {
	if opts.Limit <= 0 {
		opts.Limit = 50
	}
	if opts.Limit > 100 {
		opts.Limit = 100
	}

	var cursorPub *time.Time
	var cursorID int64
	hasCursor := false
	if opts.Cursor != "" {
		pub, id, err := decodeCursor(opts.Cursor)
		if err != nil {
			return nil, "", fmt.Errorf("invalid cursor: %w", err)
		}
		cursorPub = pub
		cursorID = id
		hasCursor = true
	}

	q, args := rebuildListQuery(userID, opts, hasCursor, cursorPub, cursorID)

	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	var out []Article
	for rows.Next() {
		var a Article
		if err := rows.Scan(&a.ID, &a.FeedID, &a.Title, &a.Link, &a.PublishedAt, &a.ContentHTML, &a.Read, &a.Starred, &a.IconHash); err != nil {
			return nil, "", err
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}

	var next string
	if len(out) > opts.Limit {
		out = out[:opts.Limit]
		last := out[len(out)-1]
		next = encodeCursor(last.PublishedAt, last.ID)
	}
	return out, next, nil
}

func rebuildListQuery(userID uuid.UUID, opts ListArticlesOpts, hasCursor bool, cursorPub *time.Time, cursorID int64) (string, []any) {
	var b strings.Builder
	args := []any{userID}
	next := 2

	b.WriteString(`
SELECT i.id, i.feed_id, i.title, i.link, i.published_at, i.content_html,
       COALESCE(a.read, false), COALESCE(a.starred, false), fi.content_sha256
FROM items i
INNER JOIN subscriptions s ON (
  i.feed_id = s.feed_name
  OR i.feed_id LIKE '%/' || s.feed_name
)
LEFT JOIN article_states a ON a.item_id = i.id AND a.user_id = s.user_id
LEFT JOIN feed_icons fi ON fi.feed_id = i.feed_id AND fi.content IS NOT NULL
WHERE s.user_id = $1
`)
	if opts.FeedName != "" {
		b.WriteString(fmt.Sprintf(` AND (i.feed_id = $%d OR i.feed_id LIKE '%%/' || $%d)`, next, next))
		args = append(args, opts.FeedName)
		next++
	}
	if opts.SubscriptionID != nil {
		b.WriteString(fmt.Sprintf(` AND s.id = $%d`, next))
		args = append(args, *opts.SubscriptionID)
		next++
	}
	if opts.FolderID != nil {
		b.WriteString(fmt.Sprintf(` AND s.folder_id = $%d`, next))
		args = append(args, *opts.FolderID)
		next++
	}
	if opts.UnreadOnly {
		b.WriteString(` AND COALESCE(a.read, false) = false`)
	}
	if opts.StarredOnly {
		b.WriteString(` AND COALESCE(a.starred, false) = true`)
	}
	if q := strings.TrimSpace(opts.Query); q != "" {
		// Title only: matching content_html false-positives on markup and
		// URLs (e.g. ".php" in WordPress links) for short queries.
		pattern := "%" + escapeILIKE(q) + "%"
		b.WriteString(fmt.Sprintf(` AND COALESCE(i.title, '') ILIKE $%d ESCAPE '\'`, next))
		args = append(args, pattern)
		next++
	}
	if hasCursor {
		b.WriteString(fmt.Sprintf(` AND (COALESCE(i.published_at, to_timestamp(0)), i.id) < (COALESCE($%d::timestamptz, to_timestamp(0)), $%d)`, next, next+1))
		args = append(args, cursorPub, cursorID)
		next += 2
	}
	b.WriteString(`
ORDER BY i.published_at DESC NULLS LAST, i.id DESC
LIMIT `)
	b.WriteString(strconv.Itoa(opts.Limit + 1))
	_ = next
	return b.String(), args
}

// GetArticleForUser returns an article if the user subscribes to its feed.
func (s *Store) GetArticleForUser(ctx context.Context, userID uuid.UUID, itemID int64) (*Article, error) {
	var a Article
	err := s.pool.QueryRow(ctx, `
SELECT i.id, i.feed_id, i.title, i.link, i.published_at, i.content_html,
       COALESCE(a.read, false), COALESCE(a.starred, false), fi.content_sha256
FROM items i
INNER JOIN subscriptions s ON (
  i.feed_id = s.feed_name
  OR i.feed_id LIKE '%/' || s.feed_name
)
LEFT JOIN article_states a ON a.item_id = i.id AND a.user_id = s.user_id
LEFT JOIN feed_icons fi ON fi.feed_id = i.feed_id AND fi.content IS NOT NULL
WHERE s.user_id = $1 AND i.id = $2
LIMIT 1
`, userID, itemID).Scan(&a.ID, &a.FeedID, &a.Title, &a.Link, &a.PublishedAt, &a.ContentHTML, &a.Read, &a.Starred, &a.IconHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func escapeILIKE(s string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(s)
}

func encodeCursor(pub *time.Time, id int64) string {
	var nano int64
	if pub != nil {
		nano = pub.UnixNano()
	}
	raw := fmt.Sprintf("%d|%d", nano, id)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeCursor(c string) (*time.Time, int64, error) {
	b, err := base64.RawURLEncoding.DecodeString(c)
	if err != nil {
		return nil, 0, err
	}
	parts := strings.Split(string(b), "|")
	if len(parts) != 2 {
		return nil, 0, errors.New("bad cursor format")
	}
	nano, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return nil, 0, err
	}
	id, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return nil, 0, err
	}
	if nano == 0 {
		return nil, id, nil
	}
	t := time.Unix(0, nano).UTC()
	return &t, id, nil
}
