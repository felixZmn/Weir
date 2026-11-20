package opml

import (
	"strings"
	"testing"
)

func TestFeedLabel(t *testing.T) {
	library := []string{
		"https://example.com/a/x",
		"https://example.com/b",
		"https://example.com/titled",
	}
	if got := FeedLabel("  Kept  ", "https://example.com/a/x", library); got != "Kept" {
		t.Fatalf("title=%q", got)
	}
	if got := FeedLabel("   ", "https://example.com/a/x", library); got != "example.com/a" {
		t.Fatalf("blank title=%q", got)
	}
	if got := FeedLabel("", "https://example.com/b", library); got != "example.com/b" {
		t.Fatalf("b=%q", got)
	}
	if got := FeedLabel("", "https://example.com/only", []string{"https://example.com/only"}); got != "example.com" {
		t.Fatalf("alone=%q", got)
	}
	if got := FeedLabel("", "https://Example.com:443/feed", []string{"https://Example.com:443/feed"}); got != "example.com" {
		t.Fatalf("port=%q", got)
	}
	if got := FeedLabel("", "not a url", []string{"not a url"}); got != "not a url" {
		t.Fatalf("bad=%q", got)
	}
}

func TestRender(t *testing.T) {
	out, err := Render(
		[]string{"Empty", "A & B"},
		[]Entry{
			{URL: "https://example.com/feed.xml", Title: "Example", Website: "https://example.com/", Folder: "A & B"},
			{URL: "https://example.com/unfiled.xml", Folder: ""},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	doc := string(out)
	if !strings.HasPrefix(doc, `<opml version="2.0">`) {
		t.Fatalf("prefix=%s", doc)
	}
	if !strings.Contains(doc, "<title>Weir subscriptions</title>") {
		t.Fatalf("head=%s", doc)
	}
	if !strings.Contains(doc, `text="A &amp; B"`) {
		t.Fatalf("escape=%s", doc)
	}
	feedAt := strings.Index(doc, `xmlUrl="https://example.com/feed.xml"`)
	if feedAt < 0 {
		t.Fatal(doc)
	}
	feed := doc[strings.LastIndex(doc[:feedAt], "<outline"):]
	for _, part := range []string{`text="Example"`, `title="Example"`, `type="rss"`, `xmlUrl="https://example.com/feed.xml"`, `htmlUrl="https://example.com/"`} {
		if !strings.Contains(feed, part) {
			t.Fatalf("missing %s in %s", part, feed)
		}
	}
	order := []string{`text=`, `title=`, `type=`, `xmlUrl=`, `htmlUrl=`}
	pos := -1
	snippet := doc[strings.Index(doc, `text="Example"`):]
	for _, key := range order {
		next := strings.Index(snippet, key)
		if next < 0 || next < pos {
			t.Fatalf("order %s in %s", key, snippet)
		}
		pos = next
	}
	unfiled := strings.Index(doc, `xmlUrl="https://example.com/unfiled.xml"`)
	folder := strings.Index(doc, `text="A &amp; B"`)
	if folder < 0 || unfiled < folder {
		t.Fatalf("unfiled not after folders: %s", doc)
	}
	if strings.Contains(doc, `htmlUrl=`) && strings.Count(doc, "htmlUrl=") != 1 {
		t.Fatalf("htmlUrl count in %s", doc)
	}
	if strings.Contains(doc, "article-title") || strings.Contains(doc, "starred") {
		t.Fatal(doc)
	}

	empty, err := Render(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(empty), "<body></body>") {
		t.Fatalf("empty=%s", empty)
	}
}

func TestRenderOrder(t *testing.T) {
	out, err := Render([]string{"b", "a", "é"}, []Entry{
		{URL: "https://b.example/x", Title: "b", Folder: "a"},
		{URL: "https://a.example/x", Title: "a", Folder: "a"},
	})
	if err != nil {
		t.Fatal(err)
	}
	doc := string(out)
	if strings.Index(doc, `text="a"`) > strings.Index(doc, `text="b"`) {
		t.Fatalf("folder order=%s", doc)
	}
	if strings.Index(doc, `text="b"`) > strings.Index(doc, `text="é"`) {
		t.Fatalf("code point order=%s", doc)
	}
	folder := doc[strings.Index(doc, `text="a" title="a"`):]
	if strings.Index(folder, `text="a" title="a" type="rss"`) > strings.Index(folder, `text="b" title="b" type="rss"`) {
		t.Fatalf("feed order=%s", doc)
	}
}
