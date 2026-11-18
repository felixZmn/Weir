package greader

import "testing"

func TestEncodeDecodeItemID(t *testing.T) {
	const id int64 = 42
	s := EncodeItemID(id)
	got, err := DecodeItemID(s)
	if err != nil {
		t.Fatal(err)
	}
	if got != id {
		t.Fatalf("got %d want %d", got, id)
	}
	dec := EncodeItemRefID(id)
	if dec != "42" {
		t.Fatalf("ref id %q", dec)
	}
	got, err = DecodeItemID(dec)
	if err != nil || got != id {
		t.Fatalf("decimal decode %d %v", got, err)
	}
}

func TestParseFeedStreamID(t *testing.T) {
	u, ok := ParseFeedStreamID("feed/https://example.com/x.xml")
	if !ok || u != "https://example.com/x.xml" {
		t.Fatalf("got %q %v", u, ok)
	}
	u, ok = ParseFeedStreamID("feed/https:/example.com/x.xml")
	if !ok || u != "https://example.com/x.xml" {
		t.Fatalf("collapsed got %q %v", u, ok)
	}
	if _, ok := ParseFeedStreamID("feed/12345"); ok {
		t.Fatal("numeric must not parse as URL")
	}
}

func TestFeedStreamIDNumeric(t *testing.T) {
	a := FeedStreamID("https://hackaday.com/feed/")
	b := FeedStreamID("https://hackaday.com/feed") // Normalize strips trailing slash
	if a != b {
		t.Fatalf("unstable id %q vs %q", a, b)
	}
	if a == "feed/https://hackaday.com/feed/" || a == "feed/https://hackaday.com/feed" {
		t.Fatalf("expected numeric stream id, got %q", a)
	}
	id, ok := ParseNumericFeedStream(a)
	if !ok || id <= 0 {
		t.Fatalf("parse numeric %q → %d %v", a, id, ok)
	}
}
