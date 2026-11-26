package icon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/felix/weir/internal/fetch"
)

type mapGet map[string][]byte

func (m mapGet) Get(_ context.Context, rawURL string) ([]byte, error) {
	b, ok := m[rawURL]
	if !ok {
		return nil, errors.New("missing")
	}
	return b, nil
}

func TestCollectPrefersFeedPicture(t *testing.T) {
	pngRaw := mustPNG(t, 4, 4)
	body := []byte(`<rss version="2.0"><channel>
<link>https://news.example/</link>
<image><url>https://cdn.example/logo.png</url></image>
</channel></rss>`)
	row, result := Collect(context.Background(), mapGet{
		"https://cdn.example/logo.png": pngRaw,
		"https://news.example/":        []byte(`<html><head><link rel="icon" href="/fav.png"></head></html>`),
		"https://news.example/fav.png": mustPNG(t, 2, 2),
	}, "https://feeds.example/rss", body, nil, false)
	if result != ResultStored || row.SourceKind != KindFeedLogo || row.SourceURL != "https://cdn.example/logo.png" {
		t.Fatalf("%s %+v", result, row)
	}
	if row.WebsiteURL != "https://news.example/" || len(row.Candidates) == 0 {
		t.Fatalf("replay list %+v", row)
	}
}

func TestCollectHostFaviconWhenOriginsDiffer(t *testing.T) {
	pngRaw := mustPNG(t, 3, 3)
	body := []byte(`<rss version="2.0"><channel><link>https://news.example/</link></channel></rss>`)
	row, result := Collect(context.Background(), mapGet{
		"https://news.example/":             []byte(`<html><head></head></html>`),
		"https://news.example/favicon.ico":  nil,
		"https://feeds.example/":            []byte(`<html><head></head></html>`),
		"https://feeds.example/favicon.ico": pngRaw,
	}, "https://feeds.example/rss", body, nil, false)
	if result != ResultStored || row.SourceKind != KindHostFavicon {
		t.Fatalf("%s kind=%s url=%s", result, row.SourceKind, row.SourceURL)
	}
}

func TestCollectKeepsBytesWhenCandidatesFail(t *testing.T) {
	prev := &Row{Content: []byte("old"), MediaType: "image/png", SourceKind: KindSiteFavicon, SourceURL: "https://news.example/a.png", Hash: "abc"}
	body := []byte(`<rss version="2.0"><channel><link>https://news.example/</link><image><url>https://cdn.example/missing.png</url></image></channel></rss>`)
	row, result := Collect(context.Background(), mapGet{}, "https://feeds.example/rss", body, prev, false)
	if result != ResultKept || !bytes.Equal(row.Content, prev.Content) {
		t.Fatalf("%s %q", result, row.Content)
	}
}

func TestCollectHTTPOrder(t *testing.T) {
	pngRaw := mustPNG(t, 4, 4)
	var siteHits int
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		siteHits++
		http.Error(w, "no", http.StatusNotFound)
	}))
	defer site.Close()
	feed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/logo.png" {
			_, _ = w.Write(pngRaw)
			return
		}
		http.NotFound(w, r)
	}))
	defer feed.Close()
	body := []byte(`<rss version="2.0"><channel><link>` + site.URL + `/</link><image><url>` + feed.URL + `/logo.png</url></image></channel></rss>`)
	row, result := Collect(context.Background(), testGetter(t), feed.URL+"/rss", body, nil, false)
	if result != ResultStored || !bytes.Equal(row.Content, pngRaw) || siteHits != 0 {
		t.Fatalf("result %s hits %d", result, siteHits)
	}
	sum := sha256.Sum256(pngRaw)
	if row.Hash != hex.EncodeToString(sum[:]) {
		t.Fatalf("hash %s", row.Hash)
	}

	fav := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/fav.png" {
			_, _ = w.Write(pngRaw)
			return
		}
		_, _ = w.Write([]byte(`<html><head><link rel="icon" href="/fav.png"></head></html>`))
	}))
	defer fav.Close()
	page := []byte(`<rss version="2.0"><channel><link>` + fav.URL + `/</link></channel></rss>`)
	row, result = Collect(context.Background(), testGetter(t), "https://feeds.example/rss", page, nil, false)
	if result != ResultStored || row.SourceKind != KindSiteFavicon || row.SourceURL != fav.URL+"/fav.png" {
		t.Fatalf("site %s %s", result, row.SourceURL)
	}

	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/favicon.ico" {
			_, _ = w.Write(pngRaw)
			return
		}
		http.NotFound(w, r)
	}))
	defer host.Close()
	row, result = Collect(context.Background(), testGetter(t), host.URL+"/rss", []byte(`<rss version="2.0"><channel><title>t</title></channel></rss>`), nil, false)
	if result != ResultStored || row.SourceKind != KindHostFavicon {
		t.Fatalf("host %s %s", result, row.SourceKind)
	}

	embedded := []byte(`<feed xmlns="http://www.w3.org/2005/Atom"><icon>data:image/png;base64,` + base64.StdEncoding.EncodeToString(pngRaw) + `</icon></feed>`)
	var calls int
	row, result = Collect(context.Background(), mapGet{}, "https://feeds.example/atom", embedded, nil, false)
	calls++
	if result != ResultStored || !bytes.Equal(row.Content, pngRaw) || row.SourceURL != "" {
		t.Fatalf("embedded %s %q", result, row.SourceURL)
	}

	miss := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer miss.Close()
	failed := []byte(`<rss version="2.0"><channel><link>` + miss.URL + `/</link><image><url>` + miss.URL + `/logo.png</url></image></channel></rss>`)
	row, result = Collect(context.Background(), testGetter(t), "https://feeds.example/rss", failed, nil, false)
	if result != ResultAbsent || row.WebsiteURL == "" || len(row.Candidates) == 0 {
		t.Fatalf("failed walk %s %+v", result, row)
	}

	var logo *httptest.Server
	logo = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ok.png" {
			_, _ = w.Write(pngRaw)
			return
		}
		http.Redirect(w, r, logo.URL+"/spin", http.StatusFound)
	}))
	defer logo.Close()
	atom := []byte(`<feed xmlns="http://www.w3.org/2005/Atom"><icon>` + logo.URL + `/spin</icon><logo>` + logo.URL + `/ok.png</logo></feed>`)
	row, result = Collect(context.Background(), testGetter(t), "https://feeds.example/atom", atom, nil, false)
	if result != ResultStored || row.SourceURL != logo.URL+"/ok.png" {
		t.Fatalf("redirect skip %s %s", result, row.SourceURL)
	}
}

func testGetter(t *testing.T) ClientGetter {
	t.Helper()
	cfg := fetch.Defaults()
	cfg.FetchTimeout = 2 * time.Second
	c := fetch.NewClient(cfg)
	c.AllowHosts = []string{"127.0.0.1"}
	return ClientGetter{Client: c}
}
