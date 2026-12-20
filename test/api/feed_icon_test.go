package api_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/felix/weir/internal/store"
	"github.com/felix/weir/internal/urlhash"
)

func TestFeedIconFollowAndETag(t *testing.T) {
	h := startHarness(t)
	url := "https://icons.example/feed.xml"
	_, name, err := urlhash.NameFromURL(url)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	pngRaw := buf.Bytes()
	feedID := "test/" + name
	if err := h.Store.SaveFeedIcon(t.Context(), store.FeedIcon{
		FeedID: feedID, Content: pngRaw, MediaType: "image/png", SourceKind: "feed-logo",
		SourceURL: "https://icons.example/logo.png", ContentSHA256: "abc123",
		Candidates: []byte(`[]`),
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Store.DeleteFeedIcon(t.Context(), feedID) })

	resp := h.do(t, http.MethodPost, "/v1/subscriptions", "icon-reader", `{"url":"`+url+`"}`)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("subscribe %d %s", resp.StatusCode, readBody(t, resp))
	}
	body := readBody(t, resp)
	if !strings.Contains(body, `"iconHash":"abc123"`) {
		t.Fatalf("create missing hash %s", body)
	}

	list := h.do(t, http.MethodGet, "/v1/subscriptions", "icon-reader", "")
	if !strings.Contains(readBody(t, list), `"iconHash":"abc123"`) {
		t.Fatal("list missing hash")
	}

	missing := h.do(t, http.MethodGet, "/v1/feeds/"+name+"/icon", "icon-other", "")
	if missing.StatusCode != http.StatusNotFound || !strings.Contains(readBody(t, missing), "not found") {
		t.Fatalf("non follower %d", missing.StatusCode)
	}
	raw := h.doRaw(t, http.MethodGet, "/v1/feeds/"+name+"/icon", "", "")
	if raw.StatusCode != http.StatusUnauthorized {
		t.Fatalf("no token %d", raw.StatusCode)
	}
	icon := h.do(t, http.MethodGet, "/v1/feeds/"+name+"/icon", "icon-reader", "")
	got, _ := io.ReadAll(icon.Body)
	_ = icon.Body.Close()
	if icon.StatusCode != http.StatusOK || !bytes.Equal(got, pngRaw) {
		t.Fatalf("icon %d %d bytes type %s", icon.StatusCode, len(got), icon.Header.Get("Content-Type"))
	}
	if icon.Header.Get("ETag") != `"abc123"` || icon.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("headers %v", icon.Header)
	}
	if icon.Header.Get("Cache-Control") != "private, max-age=86400" || icon.Header.Get("Content-Security-Policy") != "default-src 'none'" {
		t.Fatalf("cache headers %v", icon.Header)
	}
	var created map[string]any
	if err := json.Unmarshal([]byte(body), &created); err != nil {
		t.Fatal(err)
	}
	id := created["id"].(string)
	gotSub := h.do(t, http.MethodGet, "/v1/subscriptions/"+id, "icon-reader", "")
	if !strings.Contains(readBody(t, gotSub), `"iconHash":"abc123"`) {
		t.Fatal("get missing hash")
	}
	patched := h.do(t, http.MethodPatch, "/v1/subscriptions/"+id, "icon-reader", `{"title":"Hello"}`)
	if !strings.Contains(readBody(t, patched), `"iconHash":"abc123"`) {
		t.Fatal("patch missing hash")
	}
	req, err := http.NewRequest(http.MethodGet, h.Server.URL+"/v1/feeds/"+name+"/icon", nil)
	if err != nil {
		t.Fatal(err)
	}
	tok, err := h.OIDC.Token("icon-reader")
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("If-None-Match", `"abc123"`)
	again, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = again.Body.Close() }()
	if again.StatusCode != http.StatusNotModified {
		t.Fatalf("etag %d", again.StatusCode)
	}
}

func TestArticleIconHash(t *testing.T) {
	h := startHarness(t)
	url := "https://icons.example/articles.xml"
	_, name, err := urlhash.NameFromURL(url)
	if err != nil {
		t.Fatal(err)
	}
	feedID := "test/" + name
	if _, err := h.Store.UpsertItems(t.Context(), []store.Item{{
		FeedID: feedID, ItemKey: "k", Title: "Hello", Link: "https://icons.example/1",
	}}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Store.DeleteByFeed(t.Context(), feedID) })
	if err := h.Store.SaveFeedIcon(t.Context(), store.FeedIcon{
		FeedID: feedID, Content: []byte{0x89, 'P', 'N', 'G'}, MediaType: "image/png",
		SourceKind: "feed-icon", ContentSHA256: "feedhash", Candidates: []byte(`[]`),
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Store.DeleteFeedIcon(t.Context(), feedID) })
	resp := h.do(t, http.MethodPost, "/v1/subscriptions", "icon-articles", `{"url":"`+url+`"}`)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("subscribe %s", readBody(t, resp))
	}
	list := h.do(t, http.MethodGet, "/v1/articles", "icon-articles", "")
	body := readBody(t, list)
	if !strings.Contains(body, `"iconHash":"feedhash"`) {
		t.Fatalf("articles %s", body)
	}
	var page map[string]any
	if err := json.Unmarshal([]byte(body), &page); err != nil {
		t.Fatal(err)
	}
	items := page["items"].([]any)
	id := items[0].(map[string]any)["id"].(string)
	one := h.do(t, http.MethodGet, "/v1/articles/"+id, "icon-articles", "")
	if !strings.Contains(readBody(t, one), `"iconHash":"feedhash"`) {
		t.Fatal("article missing hash")
	}
}

func TestSubscriptionOmitsEmptyIconHash(t *testing.T) {
	h := startHarness(t)
	resp := h.do(t, http.MethodPost, "/v1/subscriptions", "icon-plain", `{"url":"https://plain.example/feed.xml"}`)
	body := readBody(t, resp)
	if strings.Contains(body, "iconHash") {
		t.Fatalf("empty hash included %s", body)
	}
}
