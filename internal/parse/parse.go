package parse

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/mmcdole/gofeed"
)

// Item is a parsed feed entry ready for sanitization/storage.
type Item struct {
	Key         string
	Title       string
	Link        string
	PublishedAt *time.Time
	ContentHTML string
	RawGUID     string
}

// ParseBody detects RSS/Atom/JSON Feed and returns items with stable keys.
func ParseBody(body []byte) ([]Item, error) {
	items, _, err := ParseDocument(body)
	return items, err
}

// ParseDocument returns items and publisher hints from the same body.
// Item parsing uses gofeed. Hints are read with encoding/xml so syndication
// and skip lists are not dropped. A hint scan failure leaves the hints empty
// and still returns the items.
func ParseDocument(body []byte) ([]Item, Hints, error) {
	fp := gofeed.NewParser()
	feed, err := fp.ParseString(string(body))
	if err != nil {
		return nil, Hints{}, fmt.Errorf("parse feed: %w", err)
	}
	out := make([]Item, 0, len(feed.Items))
	for _, it := range feed.Items {
		key, rawGUID := itemKey(it)
		content := it.Content
		if content == "" {
			content = it.Description
		}
		out = append(out, Item{
			Key:         key,
			Title:       it.Title,
			Link:        it.Link,
			PublishedAt: it.PublishedParsed,
			ContentHTML: content,
			RawGUID:     rawGUID,
		})
	}
	return out, scanHints(body), nil
}

func itemKey(it *gofeed.Item) (key, rawGUID string) {
	if g := strings.TrimSpace(it.GUID); g != "" {
		return g, g
	}
	// Atom often uses id
	if it.Custom != nil {
		if id := strings.TrimSpace(it.Custom["id"]); id != "" {
			return id, id
		}
	}
	if l := strings.TrimSpace(it.Link); l != "" {
		return l, ""
	}
	pub := ""
	if it.PublishedParsed != nil {
		pub = it.PublishedParsed.UTC().Format(time.RFC3339)
	}
	sum := sha256.Sum256([]byte(it.Title + "\x00" + pub))
	return hex.EncodeToString(sum[:]), ""
}
