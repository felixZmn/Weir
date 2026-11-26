package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Subscription is a per-user data-plane feed interest.
type Subscription struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	URL           string
	NormalizedURL string
	FeedName      string
	FolderID      *uuid.UUID
	Title         *string
	Website       *string
	CreatedAt     time.Time
	IconHash      string
}

const subscriptionCols = `id, user_id, url, normalized_url, feed_name, folder_id, title, website, created_at`

func scanSubscription(row pgx.Row) (*Subscription, error) {
	var sub Subscription
	err := row.Scan(
		&sub.ID, &sub.UserID, &sub.URL, &sub.NormalizedURL, &sub.FeedName, &sub.FolderID,
		&sub.Title, &sub.Website, &sub.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

// CreateSubscription inserts or returns the existing row for (user, normalized_url).
// created is true when a new row was inserted.
func (s *Store) CreateSubscription(ctx context.Context, userID uuid.UUID, rawURL, normalizedURL, feedName string, folderID *uuid.UUID) (*Subscription, bool, error) {
	return s.CreateSubscriptionWithMeta(ctx, userID, rawURL, normalizedURL, feedName, folderID, nil, nil)
}

// CreateSubscriptionWithMeta is CreateSubscription plus optional title/website.
func (s *Store) CreateSubscriptionWithMeta(ctx context.Context, userID uuid.UUID, rawURL, normalizedURL, feedName string, folderID *uuid.UUID, title, website *string) (*Subscription, bool, error) {
	id := uuid.New()
	row := s.pool.QueryRow(ctx, `
INSERT INTO subscriptions (id, user_id, url, normalized_url, feed_name, folder_id, title, website, created_at)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8, NOW())
ON CONFLICT (user_id, normalized_url) DO NOTHING
RETURNING `+subscriptionCols+`
`, id, userID, rawURL, normalizedURL, feedName, folderID, title, website)
	sub, err := scanSubscription(row)
	if err == nil {
		return sub, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, false, err
	}
	existing, err := s.GetSubscriptionByUserURL(ctx, userID, normalizedURL)
	if err != nil {
		return nil, false, err
	}
	if existing == nil {
		return nil, false, nil
	}
	// Apply optional meta on idempotent re-subscribe (title/folder from this call).
	if title != nil {
		existing, err = s.UpdateSubscriptionTitle(ctx, userID, existing.ID, *title)
		if err != nil {
			return nil, false, err
		}
	}
	if folderID != nil {
		existing, err = s.SetSubscriptionFolder(ctx, userID, existing.ID, folderID)
		if err != nil {
			return nil, false, err
		}
	}
	return existing, false, nil
}

func (s *Store) GetSubscriptionByUserURL(ctx context.Context, userID uuid.UUID, normalizedURL string) (*Subscription, error) {
	row := s.pool.QueryRow(ctx, `
SELECT `+subscriptionCols+`
FROM subscriptions WHERE user_id = $1 AND normalized_url = $2
`, userID, normalizedURL)
	sub, err := scanSubscription(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return sub, nil
}

func (s *Store) ListSubscriptionsByUser(ctx context.Context, userID uuid.UUID) ([]Subscription, error) {
	rows, err := s.pool.Query(ctx, `
SELECT `+subscriptionCols+`
FROM subscriptions WHERE user_id = $1 ORDER BY created_at ASC
`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Subscription
	for rows.Next() {
		sub, err := scanSubscription(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *sub)
	}
	return out, rows.Err()
}

func (s *Store) GetSubscriptionByIDForUser(ctx context.Context, userID, id uuid.UUID) (*Subscription, error) {
	row := s.pool.QueryRow(ctx, `
SELECT `+subscriptionCols+`
FROM subscriptions WHERE id = $1 AND user_id = $2
`, id, userID)
	sub, err := scanSubscription(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return sub, nil
}

func (s *Store) SetSubscriptionFolder(ctx context.Context, userID, id uuid.UUID, folderID *uuid.UUID) (*Subscription, error) {
	row := s.pool.QueryRow(ctx, `
UPDATE subscriptions SET folder_id = $3
WHERE id = $1 AND user_id = $2
RETURNING `+subscriptionCols+`
`, id, userID, folderID)
	sub, err := scanSubscription(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return sub, nil
}

// UpdateSubscriptionTitle sets the display title (empty clears to NULL).
func (s *Store) UpdateSubscriptionTitle(ctx context.Context, userID, id uuid.UUID, title string) (*Subscription, error) {
	title = strings.TrimSpace(title)
	var titleArg any
	if title != "" {
		titleArg = title
	}
	row := s.pool.QueryRow(ctx, `
UPDATE subscriptions SET title = $3
WHERE id = $1 AND user_id = $2
RETURNING `+subscriptionCols+`
`, id, userID, titleArg)
	sub, err := scanSubscription(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return sub, nil
}

// UpdateSubscriptionWebsite sets the site htmlUrl (empty clears to NULL).
func (s *Store) UpdateSubscriptionWebsite(ctx context.Context, userID, id uuid.UUID, website string) (*Subscription, error) {
	website = strings.TrimSpace(website)
	var websiteArg any
	if website != "" {
		websiteArg = website
	}
	row := s.pool.QueryRow(ctx, `
UPDATE subscriptions SET website = $3
WHERE id = $1 AND user_id = $2
RETURNING `+subscriptionCols+`
`, id, userID, websiteArg)
	sub, err := scanSubscription(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return sub, nil
}

// DeleteSubscriptionByIDForUser deletes if owned; returns normalized_url of deleted row, or ("", false, nil) if not found.
func (s *Store) DeleteSubscriptionByIDForUser(ctx context.Context, userID, id uuid.UUID) (normalizedURL string, deleted bool, err error) {
	err = s.pool.QueryRow(ctx, `
DELETE FROM subscriptions WHERE id = $1 AND user_id = $2
RETURNING normalized_url
`, id, userID).Scan(&normalizedURL)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return normalizedURL, true, nil
}

func (s *Store) CountSubscriptionsByNormalizedURL(ctx context.Context, normalizedURL string) (int64, error) {
	var n int64
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM subscriptions WHERE normalized_url = $1`, normalizedURL).Scan(&n)
	return n, err
}

func (s *Store) CountSubscriptionsByUser(ctx context.Context, userID uuid.UUID) (int64, error) {
	var n int64
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM subscriptions WHERE user_id = $1`, userID).Scan(&n)
	return n, err
}

// SubscriptionPatch names the columns a caller is changing.
// An empty title or website stores NULL. A nil FolderID unfiles the feed.
type SubscriptionPatch struct {
	TitleSet      bool
	Title         string
	WebsiteSet    bool
	Website       string
	FolderSet     bool
	FolderID      *uuid.UUID
	URLSet        bool
	URL           string
	NormalizedURL string
	FeedName      string
}

// UpdateSubscription applies the marked columns in one transaction.
// A new normalized URL already stored for this user returns "already followed" and rolls back.
func (s *Store) UpdateSubscription(ctx context.Context, userID, id uuid.UUID, patch SubscriptionPatch) (*Subscription, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	row := tx.QueryRow(ctx, `
SELECT `+subscriptionCols+`
FROM subscriptions WHERE id = $1 AND user_id = $2
FOR UPDATE
`, id, userID)
	current, err := scanSubscription(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	url := current.URL
	normalized := current.NormalizedURL
	feedName := current.FeedName
	if patch.URLSet && patch.NormalizedURL != current.NormalizedURL {
		var n int
		if err := tx.QueryRow(ctx, `
SELECT COUNT(*) FROM subscriptions
WHERE user_id = $1 AND normalized_url = $2 AND id <> $3
`, userID, patch.NormalizedURL, id).Scan(&n); err != nil {
			return nil, err
		}
		if n > 0 {
			return nil, errors.New("already followed")
		}
	}
	if patch.URLSet {
		url = patch.URL
		normalized = patch.NormalizedURL
		feedName = patch.FeedName
	}

	title := current.Title
	if patch.TitleSet {
		title = nil
		if trimmed := strings.TrimSpace(patch.Title); trimmed != "" {
			title = &trimmed
		}
	}
	website := current.Website
	if patch.WebsiteSet {
		website = nil
		if trimmed := strings.TrimSpace(patch.Website); trimmed != "" {
			website = &trimmed
		}
	}
	folderID := current.FolderID
	if patch.FolderSet {
		folderID = patch.FolderID
	}

	updated, err := scanSubscription(tx.QueryRow(ctx, `
UPDATE subscriptions
SET url = $3, normalized_url = $4, feed_name = $5, folder_id = $6, title = $7, website = $8
WHERE id = $1 AND user_id = $2
RETURNING `+subscriptionCols+`
`, id, userID, url, normalized, feedName, folderID, title, website))
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return updated, nil
}

// ImportFeed is one feed added by an OPML confirm.
type ImportFeed struct {
	URL           string
	NormalizedURL string
	FeedName      string
	Title         *string
	Website       *string
	Folder        string
}

// ImportLibrary inserts folders and feeds in one transaction.
// A normalized URL this user already follows returns "import did not complete".
func (s *Store) ImportLibrary(ctx context.Context, userID uuid.UUID, folderNames []string, feeds []ImportFeed) (foldersCreated, feedsAdded int, err error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback(ctx)

	names := make([]string, 0, len(folderNames)+len(feeds))
	seenName := map[string]bool{}
	addName := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" || seenName[name] {
			return
		}
		seenName[name] = true
		names = append(names, name)
	}
	for _, name := range folderNames {
		addName(name)
	}
	for _, feed := range feeds {
		addName(feed.Folder)
	}

	folderIDs := map[string]uuid.UUID{}
	for _, name := range names {
		var id uuid.UUID
		err := tx.QueryRow(ctx, `SELECT id FROM folders WHERE user_id = $1 AND name = $2`, userID, name).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			id = uuid.New()
			if _, err := tx.Exec(ctx, `
INSERT INTO folders (id, user_id, name, created_at, updated_at)
VALUES ($1, $2, $3, NOW(), NOW())
`, id, userID, name); err != nil {
				return 0, 0, err
			}
			foldersCreated++
		} else if err != nil {
			return 0, 0, err
		}
		folderIDs[name] = id
	}

	for _, feed := range feeds {
		var existing uuid.UUID
		err := tx.QueryRow(ctx, `
SELECT id FROM subscriptions WHERE user_id = $1 AND normalized_url = $2
`, userID, feed.NormalizedURL).Scan(&existing)
		if err == nil {
			return 0, 0, errors.New("import did not complete")
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return 0, 0, err
		}
		var folderID *uuid.UUID
		if id, ok := folderIDs[strings.TrimSpace(feed.Folder)]; ok && strings.TrimSpace(feed.Folder) != "" {
			folderID = &id
		}
		if _, err := tx.Exec(ctx, `
INSERT INTO subscriptions (id, user_id, url, normalized_url, feed_name, folder_id, title, website, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
`, uuid.New(), userID, feed.URL, feed.NormalizedURL, feed.FeedName, folderID, feed.Title, feed.Website); err != nil {
			return 0, 0, err
		}
		feedsAdded++
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, 0, err
	}
	return foldersCreated, feedsAdded, nil
}
