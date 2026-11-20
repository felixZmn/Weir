package store

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestUpsertReportsChange(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := NewPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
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
	s := New(pool)
	feedID := "ns/items-change"
	if err := s.DeleteByFeed(ctx, feedID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.DeleteByFeed(ctx, feedID) })
	when := time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC)
	item := Item{FeedID: feedID, ItemKey: "k1", Title: "Same", Link: "https://example.com/1", PublishedAt: &when, ContentHTML: "<p>body</p>"}
	changed, err := s.UpsertItems(ctx, []Item{item})
	if err != nil || !changed {
		t.Fatalf("insert changed=%v err=%v", changed, err)
	}
	changed, err = s.UpsertItems(ctx, []Item{item})
	if err != nil || changed {
		t.Fatalf("repeat changed=%v err=%v", changed, err)
	}
	item.Title = "Edited"
	changed, err = s.UpsertItems(ctx, []Item{item})
	if err != nil || !changed {
		t.Fatalf("title changed=%v err=%v", changed, err)
	}
	item.ItemKey = "k2"
	changed, err = s.UpsertItems(ctx, []Item{item})
	if err != nil || !changed {
		t.Fatalf("new key changed=%v err=%v", changed, err)
	}
}
