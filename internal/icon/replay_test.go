package icon

import (
	"bytes"
	"context"
	"testing"
)

func TestReplayEmbeddedAndURL(t *testing.T) {
	embedded := &Row{
		Content: mustPNG(t, 2, 2), MediaType: "image/png", SourceKind: KindFeedIcon, Hash: "h",
		Candidates: []StoredCandidate{{Kind: KindFeedIcon, Embedded: true}},
	}
	row, result := Collect(context.Background(), mapGet{}, "https://feeds.example/rss", nil, embedded, true)
	if result != ResultKept || !bytes.Equal(row.Content, embedded.Content) {
		t.Fatalf("embedded %s", result)
	}
	pngRaw := mustPNG(t, 5, 5)
	prev := &Row{
		Content: []byte("old"), MediaType: "image/png", SourceKind: KindSiteFavicon,
		SourceURL: "https://news.example/old.png", Hash: "old",
		Candidates: []StoredCandidate{{Kind: KindSiteFavicon, URL: "https://news.example/new.png"}},
	}
	row, result = Collect(context.Background(), mapGet{"https://news.example/new.png": pngRaw}, "https://feeds.example/rss", nil, prev, true)
	if result != ResultStored || row.Hash == "old" || row.SourceURL != "https://news.example/new.png" {
		t.Fatalf("replace %s %+v", result, row)
	}
	row, result = Collect(context.Background(), mapGet{}, "https://feeds.example/rss", nil, prev, true)
	if result != ResultKept || !bytes.Equal(row.Content, []byte("old")) {
		t.Fatalf("failed replay %s %q", result, row.Content)
	}
}
