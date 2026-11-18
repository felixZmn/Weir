package store

import (
	"context"
	"errors"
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
	CreatedAt     time.Time
}

// CreateSubscription inserts or returns the existing row for (user, normalized_url).
// created is true when a new row was inserted.
func (s *Store) CreateSubscription(ctx context.Context, userID uuid.UUID, rawURL, normalizedURL, feedName string, folderID *uuid.UUID) (*Subscription, bool, error) {
	id := uuid.New()
	var sub Subscription
	err := s.pool.QueryRow(ctx, `
INSERT INTO subscriptions (id, user_id, url, normalized_url, feed_name, folder_id, created_at)
VALUES ($1,$2,$3,$4,$5,$6, NOW())
ON CONFLICT (user_id, normalized_url) DO NOTHING
RETURNING id, user_id, url, normalized_url, feed_name, folder_id, created_at
`, id, userID, rawURL, normalizedURL, feedName, folderID).Scan(
		&sub.ID, &sub.UserID, &sub.URL, &sub.NormalizedURL, &sub.FeedName, &sub.FolderID, &sub.CreatedAt)
	if err == nil {
		return &sub, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, false, err
	}
	existing, err := s.GetSubscriptionByUserURL(ctx, userID, normalizedURL)
	if err != nil {
		return nil, false, err
	}
	return existing, false, nil
}

func (s *Store) GetSubscriptionByUserURL(ctx context.Context, userID uuid.UUID, normalizedURL string) (*Subscription, error) {
	var sub Subscription
	err := s.pool.QueryRow(ctx, `
SELECT id, user_id, url, normalized_url, feed_name, folder_id, created_at
FROM subscriptions WHERE user_id = $1 AND normalized_url = $2
`, userID, normalizedURL).Scan(
		&sub.ID, &sub.UserID, &sub.URL, &sub.NormalizedURL, &sub.FeedName, &sub.FolderID, &sub.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (s *Store) ListSubscriptionsByUser(ctx context.Context, userID uuid.UUID) ([]Subscription, error) {
	rows, err := s.pool.Query(ctx, `
SELECT id, user_id, url, normalized_url, feed_name, folder_id, created_at
FROM subscriptions WHERE user_id = $1 ORDER BY created_at ASC
`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Subscription
	for rows.Next() {
		var sub Subscription
		if err := rows.Scan(&sub.ID, &sub.UserID, &sub.URL, &sub.NormalizedURL, &sub.FeedName, &sub.FolderID, &sub.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, sub)
	}
	return out, rows.Err()
}

func (s *Store) GetSubscriptionByIDForUser(ctx context.Context, userID, id uuid.UUID) (*Subscription, error) {
	var sub Subscription
	err := s.pool.QueryRow(ctx, `
SELECT id, user_id, url, normalized_url, feed_name, folder_id, created_at
FROM subscriptions WHERE id = $1 AND user_id = $2
`, id, userID).Scan(
		&sub.ID, &sub.UserID, &sub.URL, &sub.NormalizedURL, &sub.FeedName, &sub.FolderID, &sub.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (s *Store) SetSubscriptionFolder(ctx context.Context, userID, id uuid.UUID, folderID *uuid.UUID) (*Subscription, error) {
	var sub Subscription
	err := s.pool.QueryRow(ctx, `
UPDATE subscriptions SET folder_id = $3
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, url, normalized_url, feed_name, folder_id, created_at
`, id, userID, folderID).Scan(
		&sub.ID, &sub.UserID, &sub.URL, &sub.NormalizedURL, &sub.FeedName, &sub.FolderID, &sub.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &sub, nil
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
