package integration_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/felix/weir/internal/store"
)

func TestUpsertAndCount(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := store.NewPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	// Ensure schema for ad-hoc runs
	_, err = pool.Exec(ctx, `
CREATE TABLE IF NOT EXISTS items (
    id BIGSERIAL PRIMARY KEY,
    feed_id TEXT NOT NULL,
    item_key TEXT NOT NULL,
    title TEXT,
    link TEXT,
    published_at TIMESTAMPTZ,
    content_html TEXT,
    raw_guid TEXT,
    first_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (feed_id, item_key)
)`)
	if err != nil {
		t.Fatal(err)
	}
	s := store.New(pool)
	feedID := "ns/feed-test"
	_ = s.DeleteByFeed(ctx, feedID)
	now := time.Now().UTC()
	_, err = s.UpsertItems(ctx, []store.Item{{
		FeedID: feedID, ItemKey: "k1", Title: "t", ContentHTML: "<p>x</p>", PublishedAt: &now,
	}})
	if err != nil {
		t.Fatal(err)
	}
	// upsert same key — still one row
	_, err = s.UpsertItems(ctx, []store.Item{{
		FeedID: feedID, ItemKey: "k1", Title: "t2", ContentHTML: "<p>y</p>",
	}})
	if err != nil {
		t.Fatal(err)
	}
	n, err := s.CountByFeed(ctx, feedID)
	if err != nil || n != 1 {
		t.Fatalf("count=%d err=%v", n, err)
	}
	_ = s.DeleteByFeed(ctx, feedID)
}
