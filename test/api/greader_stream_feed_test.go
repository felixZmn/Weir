package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/felix/weir/internal/api/greader"
	"github.com/felix/weir/internal/store"
	"github.com/felix/weir/internal/urlhash"
)

func TestGreaderFeedStreamScopedPagination(t *testing.T) {
	h := startHarness(t)
	_, auth, _ := greaderLogin(t, h, "stream-feed", "stream-feed@example.com")
	T := greaderEditToken(t, h, auth)

	feedA := "https://example.com/feed-a.xml"
	feedB := "https://example.com/feed-b.xml"
	_, nameA, err := urlhash.NameFromURL(feedA)
	if err != nil {
		t.Fatal(err)
	}
	_, nameB, err := urlhash.NameFromURL(feedB)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	t1 := now.Add(-2 * time.Hour)
	t2 := now.Add(-1 * time.Hour)
	t3 := now
	if _, err := h.Store.UpsertItems(context.Background(), []store.Item{
		{FeedID: "weir/" + nameA, ItemKey: "a1", Title: "A1", PublishedAt: &t1},
		{FeedID: "weir/" + nameA, ItemKey: "a2", Title: "A2", PublishedAt: &t2},
		{FeedID: "weir/" + nameB, ItemKey: "b1", Title: "B1", PublishedAt: &t3},
	}); err != nil {
		t.Fatal(err)
	}
	for _, u := range []string{feedA, feedB} {
		form := url.Values{"T": {T}, "quickadd": {u}}
		req, _ := http.NewRequest(http.MethodPost, h.Server.URL+"/reader/api/0/subscription/quickadd", strings.NewReader(form.Encode()))
		req.Header.Set("Authorization", "GoogleLogin auth="+auth)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != 200 {
			t.Fatalf("quickadd %s: %d %s", u, resp.StatusCode, readBody(t, resp))
		}
		_ = resp.Body.Close()
	}

	streamA := greader.FeedStreamID(feedA)
	req, _ := http.NewRequest(http.MethodGet, h.Server.URL+"/reader/api/0/stream/contents?n=1&s="+url.QueryEscape(streamA), nil)
	req.Header.Set("Authorization", "GoogleLogin auth="+auth)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body := readBody(t, resp)
	if resp.StatusCode != 200 {
		t.Fatalf("contents %d %s", resp.StatusCode, body)
	}
	var page map[string]any
	if err := json.Unmarshal([]byte(body), &page); err != nil {
		t.Fatal(err)
	}
	items := page["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("want 1 item from feed A, got %d: %s", len(items), body)
	}
	first := items[0].(map[string]any)
	if first["title"] != "A2" {
		t.Fatalf("want newest A item A2, got %#v", first["title"])
	}
	origin := first["origin"].(map[string]any)
	if origin["streamId"] != streamA {
		t.Fatalf("origin streamId=%v want %s", origin["streamId"], streamA)
	}
	cont, _ := page["continuation"].(string)
	if cont == "" {
		t.Fatal("expected continuation for remaining A item")
	}

	req, _ = http.NewRequest(http.MethodGet, h.Server.URL+"/reader/api/0/stream/contents?n=1&c="+url.QueryEscape(cont)+"&s="+url.QueryEscape(streamA), nil)
	req.Header.Set("Authorization", "GoogleLogin auth="+auth)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body = readBody(t, resp)
	var page2 map[string]any
	_ = json.Unmarshal([]byte(body), &page2)
	items2 := page2["items"].([]any)
	if len(items2) != 1 || items2[0].(map[string]any)["title"] != "A1" {
		t.Fatalf("page2 want A1, got %s", body)
	}
}

func TestGreaderEditRequiresToken(t *testing.T) {
	h := startHarness(t)
	_, auth, _ := greaderLogin(t, h, "tok-req", "tok-req@example.com")
	form := url.Values{
		"ac": {"subscribe"},
		"s":  {"feed/https://example.com/needs-token.xml"},
	}
	req, _ := http.NewRequest(http.MethodPost, h.Server.URL+"/reader/api/0/subscription/edit", strings.NewReader(form.Encode()))
	req.Header.Set("Authorization", "GoogleLogin auth="+auth)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body := readBody(t, resp)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("want 401 without T, got %d %s", resp.StatusCode, body)
	}
	if resp.Header.Get("X-Reader-Google-Bad-Token") != "true" {
		t.Fatal("missing bad-token header")
	}
}

func TestGreaderEditTitleAndFolder(t *testing.T) {
	h := startHarness(t)
	_, auth, _ := greaderLogin(t, h, "edit-meta", "edit-meta@example.com")
	T := greaderEditToken(t, h, auth)
	feedURL := "https://example.com/named-feed-" + strings.ReplaceAll(t.Name(), "/", "-") + ".xml"
	form := url.Values{
		"T":  {T},
		"ac": {"subscribe"},
		"s":  {"feed/" + feedURL},
		"t":  {"My Named Feed"},
		"a":  {"user/-/label/Tech"},
	}
	req, _ := http.NewRequest(http.MethodPost, h.Server.URL+"/reader/api/0/subscription/edit", strings.NewReader(form.Encode()))
	req.Header.Set("Authorization", "GoogleLogin auth="+auth)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("subscribe %d %s", resp.StatusCode, readBody(t, resp))
	}
	_ = resp.Body.Close()

	req, _ = http.NewRequest(http.MethodGet, h.Server.URL+"/reader/api/0/subscription/list", nil)
	req.Header.Set("Authorization", "GoogleLogin auth="+auth)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body := readBody(t, resp)
	var list map[string]any
	_ = json.Unmarshal([]byte(body), &list)
	subs := list["subscriptions"].([]any)
	if len(subs) != 1 {
		t.Fatalf("subs=%s", body)
	}
	s0 := subs[0].(map[string]any)
	if s0["title"] != "My Named Feed" {
		t.Fatalf("title=%v", s0["title"])
	}
	cats := s0["categories"].([]any)
	if len(cats) != 1 || cats[0].(map[string]any)["label"] != "Tech" {
		t.Fatalf("categories=%v", cats)
	}

	T2 := greaderEditToken(t, h, auth)
	form = url.Values{
		"T":  {T2},
		"ac": {"edit"},
		"s":  {s0["id"].(string)},
		"t":  {"Renamed"},
	}
	req, _ = http.NewRequest(http.MethodPost, h.Server.URL+"/reader/api/0/subscription/edit", strings.NewReader(form.Encode()))
	req.Header.Set("Authorization", "GoogleLogin auth="+auth)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("edit %d %s", resp.StatusCode, readBody(t, resp))
	}
	_ = resp.Body.Close()

	req, _ = http.NewRequest(http.MethodGet, h.Server.URL+"/reader/api/0/subscription/list", nil)
	req.Header.Set("Authorization", "GoogleLogin auth="+auth)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body = readBody(t, resp)
	if !strings.Contains(body, `"title":"Renamed"`) {
		t.Fatalf("expected renamed title: %s", body)
	}
}

func TestGreaderUnsubscribeLastFollowerDeletesFeed(t *testing.T) {
	h := startHarness(t)
	_, auth, _ := greaderLogin(t, h, "gc-greader", "gc-greader@example.com")
	token := greaderEditToken(t, h, auth)
	raw := "https://example.com/gc-greader-" + strings.ReplaceAll(t.Name(), "/", "-") + ".xml"
	_, feedName, err := urlhash.NameFromURL(raw)
	if err != nil {
		t.Fatal(err)
	}
	form := url.Values{"T": {token}, "ac": {"subscribe"}, "s": {"feed/" + raw}}
	req, _ := http.NewRequest(http.MethodPost, h.Server.URL+"/reader/api/0/subscription/edit", strings.NewReader(form.Encode()))
	req.Header.Set("Authorization", "GoogleLogin auth="+auth)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("subscribe %d %s", resp.StatusCode, readBody(t, resp))
	}
	_ = resp.Body.Close()
	if !feedPresent(t, h, feedName) {
		t.Fatal("feed was not ensured")
	}
	token = greaderEditToken(t, h, auth)
	form = url.Values{"T": {token}, "ac": {"unsubscribe"}, "s": {"feed/" + raw}}
	req, _ = http.NewRequest(http.MethodPost, h.Server.URL+"/reader/api/0/subscription/edit", strings.NewReader(form.Encode()))
	req.Header.Set("Authorization", "GoogleLogin auth="+auth)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body := readBody(t, resp)
	if resp.StatusCode != http.StatusOK || strings.TrimSpace(body) != "OK" {
		t.Fatalf("unsubscribe %d %s", resp.StatusCode, body)
	}
	if feedPresent(t, h, feedName) {
		t.Fatal("feed remains after the last sync unsubscribe")
	}
}
