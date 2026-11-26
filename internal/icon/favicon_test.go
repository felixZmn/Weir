package icon

import "testing"

func TestFaviconPrefersSquareAnyThenClosest(t *testing.T) {
	page := []byte(`<html><head>
<link rel="icon" href="/wide.png" sizes="64x32">
<link rel="apple-touch-icon" href="/apple.png" sizes="180x180">
<link rel="icon" href="/any.svg" sizes="any">
<link rel="icon" href="/near.png" sizes="48x48">
</head><body><link rel="icon" href="/body.png"></body></html>`)
	got := FaviconURL(page, "https://news.example/page")
	if got != "https://news.example/any.svg" {
		t.Fatalf("any wins, got %s", got)
	}
	page = []byte(`<html><head>
<link rel="icon" href="/wide.png" sizes="64x32">
<link rel="icon" href="/near.png" sizes="48x48">
<link rel="icon" href="/far.png" sizes="16x16">
</head></html>`)
	got = FaviconURL(page, "https://news.example/page")
	if got != "https://news.example/near.png" {
		t.Fatalf("closest, got %s", got)
	}
	page = []byte(`<html><head><link rel="shortcut icon" href="fav.ico"></head></html>`)
	got = FaviconURL(page, "https://news.example/blog/index.html")
	if got != "https://news.example/blog/fav.ico" {
		t.Fatalf("relative, got %s", got)
	}
	if RootFavicon("https://news.example/blog") != "https://news.example/favicon.ico" {
		t.Fatal("root")
	}
}
