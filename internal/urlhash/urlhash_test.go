package urlhash

import "testing"

func TestNormalizeEquivalents(t *testing.T) {
	a, err := Normalize("HTTPS://Example.com/feed/")
	if err != nil {
		t.Fatal(err)
	}
	b, err := Normalize("https://example.com/feed")
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatalf("expected equal, got %q vs %q", a, b)
	}
	if Name(a) != Name(b) {
		t.Fatal("names should match")
	}
}

func TestNormalizePreservesQuery(t *testing.T) {
	a, _ := Normalize("https://example.com/feed?x=1")
	b, _ := Normalize("https://example.com/feed?x=2")
	if a == b {
		t.Fatal("query must differentiate identity")
	}
	if Name(a) == Name(b) {
		t.Fatal("different query must yield different Feed names")
	}
}

func TestNameLength(t *testing.T) {
	_, name, err := NameFromURL("https://example.com/feed.xml")
	if err != nil {
		t.Fatal(err)
	}
	if len(name) > 63 {
		t.Fatalf("name too long: %d", len(name))
	}
	if name[:5] != "feed-" {
		t.Fatalf("prefix: %s", name)
	}
}

func TestDefaultPortStripped(t *testing.T) {
	a, _ := Normalize("https://example.com:443/feed")
	b, _ := Normalize("https://example.com/feed")
	if a != b {
		t.Fatalf("%q != %q", a, b)
	}
}
