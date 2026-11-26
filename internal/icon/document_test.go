package icon

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"testing"
)

func TestScanDocumentOrderAndIgnoreItems(t *testing.T) {
	body := []byte(`<?xml version="1.0"?>
<rss version="2.0"><channel>
  <link>https://news.example/home</link>
  <image><url>https://news.example/logo.png</url><title>n</title><link>https://news.example/</link></image>
  <item><title>One</title><image><url>https://news.example/item.png</url></image></item>
</channel></rss>`)
	cands, site := ScanDocument(body, "https://feeds.example/rss")
	if site != "https://news.example/home" {
		t.Fatalf("website %q", site)
	}
	if len(cands) != 1 || cands[0].Kind != KindFeedLogo || cands[0].URL != "https://news.example/logo.png" {
		t.Fatalf("candidates %+v", cands)
	}
}

func TestScanAtomIconBeforeLogo(t *testing.T) {
	body := []byte(`<feed xmlns="http://www.w3.org/2005/Atom">
  <link rel="self" href="https://feeds.example/atom"/>
  <link rel="alternate" type="text/html" href="https://news.example/"/>
  <icon>icon.png</icon>
  <logo>https://news.example/logo.png</logo>
  <entry><icon>https://news.example/entry.png</icon></entry>
</feed>`)
	cands, site := ScanDocument(body, "https://feeds.example/atom")
	if site != "https://news.example/" {
		t.Fatalf("website %q", site)
	}
	if len(cands) != 2 || cands[0].Kind != KindFeedIcon || cands[0].URL != "https://feeds.example/icon.png" {
		t.Fatalf("small %+v", cands)
	}
	if cands[1].Kind != KindFeedLogo {
		t.Fatalf("large %+v", cands[1])
	}
}

func TestScanJSONAndDataImage(t *testing.T) {
	pngRaw := mustPNG(t, 2, 2)
	body := []byte(`{"favicon":"data:image/png;base64,` + pngB64(pngRaw) + `","icon":"https://cdn.example/logo.png","home_page_url":"https://news.example/"}`)
	cands, site := ScanDocument(body, "https://feeds.example/feed.json")
	if site != "https://news.example/" || len(cands) != 2 {
		t.Fatalf("site %q cands %+v", site, cands)
	}
	if !cands[0].Embedded || !bytes.Equal(cands[0].Data, pngRaw) || cands[0].URL != "" {
		t.Fatalf("embedded %+v", cands[0])
	}
	if cands[1].URL != "https://cdn.example/logo.png" {
		t.Fatalf("logo %q", cands[1].URL)
	}
}

func TestScanIgnoresItunesAndItem(t *testing.T) {
	body := []byte(`<rss version="2.0" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel>
  <itunes:image href="https://news.example/itunes.png"/>
  <item><itunes:image href="https://news.example/ep.png"/></item>
</channel></rss>`)
	cands, _ := ScanDocument(body, "https://feeds.example/rss")
	if len(cands) != 0 {
		t.Fatalf("got %+v", cands)
	}
}

func mustPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func pngB64(b []byte) string {
	return base64.StdEncoding.EncodeToString(b)
}
