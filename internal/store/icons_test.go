package store

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"os"
	"testing"

	"github.com/google/uuid"
)

func TestFeedIconRoundTrip(t *testing.T) {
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
	sql, err := os.ReadFile("../../db/migrations/000005_create_feed_icons.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(sql)); err != nil {
		t.Fatal(err)
	}
	s := New(pool)
	id := "default/icon-" + uuid.NewString()
	t.Cleanup(func() { _ = s.DeleteFeedIcon(context.Background(), id) })

	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	pngRaw := buf.Bytes()
	if err := s.SaveFeedIcon(ctx, FeedIcon{
		FeedID: id, WebsiteURL: "https://news.example/", Candidates: []byte(`[{"kind":"feed-logo","url":"https://cdn.example/a.png"}]`),
	}); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetFeedIcon(ctx, id)
	if err != nil || got == nil || got.Content != nil || got.WebsiteURL != "https://news.example/" {
		t.Fatalf("empty picture %+v %v", got, err)
	}
	if err := s.SaveFeedIcon(ctx, FeedIcon{
		FeedID: id, Content: pngRaw, MediaType: "image/png", SourceKind: "feed-logo",
		SourceURL: "https://cdn.example/a.png", ContentSHA256: "abc",
		WebsiteURL: "https://news.example/", Candidates: []byte(`[]`),
	}); err != nil {
		t.Fatal(err)
	}
	hash, err := s.IconHash(ctx, id)
	if err != nil || hash != "abc" {
		t.Fatalf("hash %q %v", hash, err)
	}
	if err := s.SaveFeedIcon(ctx, FeedIcon{FeedID: id, Content: pngRaw}); err == nil {
		t.Fatal("partial row")
	}
	if err := s.SaveFeedIcon(ctx, FeedIcon{
		FeedID: id, Content: pngRaw, MediaType: "text/html", SourceKind: "feed-logo", ContentSHA256: "abc",
	}); err == nil {
		t.Fatal("bad type")
	}
	if err := s.SaveFeedIcon(ctx, FeedIcon{
		FeedID: id, WebsiteURL: "https://other.example/", Candidates: []byte(`[]`),
	}); err != nil {
		t.Fatal(err)
	}
	got, err = s.GetFeedIcon(ctx, id)
	if err != nil || !bytes.Equal(got.Content, pngRaw) || got.ContentSHA256 != "abc" || got.WebsiteURL != "https://other.example/" {
		t.Fatalf("kept %+v %v", got, err)
	}
	hashes, err := s.IconHashes(ctx, []string{id, "missing"})
	if err != nil || hashes[id] != "abc" || len(hashes) != 1 {
		t.Fatalf("hashes %+v %v", hashes, err)
	}
	other := id + "-other"
	if err := s.SaveFeedIcon(ctx, FeedIcon{
		FeedID: other, Content: pngRaw, MediaType: "image/png", SourceKind: "feed-icon",
		ContentSHA256: "def", Candidates: []byte(`[]`),
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.DeleteFeedIcon(context.Background(), other) })
	tooBig := make([]byte, 1_000_001)
	if err := s.SaveFeedIcon(ctx, FeedIcon{
		FeedID: id, Content: tooBig, MediaType: "image/png", SourceKind: "feed-logo", ContentSHA256: "big",
	}); err == nil {
		t.Fatal("oversize content")
	}
	if err := s.SaveFeedIcon(ctx, FeedIcon{
		FeedID: id, Content: pngRaw, MediaType: "image/png", SourceKind: "nope", ContentSHA256: "abc",
	}); err == nil {
		t.Fatal("bad kind")
	}
	if err := s.DeleteFeedIcon(ctx, id); err != nil {
		t.Fatal(err)
	}
	kept, err := s.GetFeedIcon(ctx, other)
	if err != nil || kept == nil || kept.ContentSHA256 != "def" {
		t.Fatalf("other row %+v %v", kept, err)
	}
	got, err = s.GetFeedIcon(ctx, id)
	if err != nil || got != nil {
		t.Fatalf("deleted %+v %v", got, err)
	}
}
