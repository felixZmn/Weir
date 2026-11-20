package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/felix/weir/internal/urlhash"
	"github.com/google/uuid"
)

func TestSubscriptionEdit(t *testing.T) {
	h := startHarness(t)
	owner := "sub-edit-" + uuid.NewString()
	other := "sub-edit-other-" + uuid.NewString()
	ctx := context.Background()

	folder := createFolder(t, h, owner, "Shelf")
	sub := getSub(t, h, owner, subscribe(t, h, owner, "https://example.com/edit-"+folder+".xml"))
	if sub["folderId"] != nil {
		t.Fatalf("started filed: %v", sub["folderId"])
	}

	moved := patchSub(t, h, owner, sub["id"].(string), `{"folderId":"`+folder+`"}`, http.StatusOK)
	if moved["folderId"] != folder || moved["url"] != sub["url"] || moved["feedName"] != sub["feedName"] {
		t.Fatalf("folder patch=%v", moved)
	}
	if _, ok := moved["title"]; ok {
		t.Fatalf("folder patch set title: %v", moved["title"])
	}
	if _, ok := moved["website"]; ok {
		t.Fatalf("folder patch set website")
	}

	titled := patchSub(t, h, owner, sub["id"].(string), `{"title":"Example","website":"https://example.com/"}`, http.StatusOK)
	if titled["title"] != "Example" || titled["website"] != "https://example.com/" || titled["folderId"] != folder {
		t.Fatalf("title patch=%v", titled)
	}
	cleared := patchSub(t, h, owner, sub["id"].(string), `{"title":"","website":""}`, http.StatusOK)
	if _, ok := cleared["title"]; ok {
		t.Fatalf("empty title stayed: %v", cleared["title"])
	}
	if _, ok := cleared["website"]; ok {
		t.Fatalf("empty website stayed")
	}
	if cleared["folderId"] != folder {
		t.Fatalf("clear unfiled the feed")
	}
	again := patchSub(t, h, owner, sub["id"].(string), `{"title":"Example","website":"https://example.com/"}`, http.StatusOK)
	nulled := patchSub(t, h, owner, sub["id"].(string), `{"title":null,"website":null}`, http.StatusOK)
	if _, ok := nulled["title"]; ok || again["title"] == nil {
		t.Fatalf("null clear failed: again=%v nulled=%v", again["title"], nulled["title"])
	}
	if _, ok := nulled["website"]; ok {
		t.Fatal("null website stayed")
	}

	unfiled := patchSub(t, h, owner, sub["id"].(string), `{"folderId":null}`, http.StatusOK)
	if unfiled["folderId"] != nil {
		t.Fatalf("unfile=%v", unfiled["folderId"])
	}
	refiled := patchSub(t, h, owner, sub["id"].(string), `{"folderId":"`+folder+`"}`, http.StatusOK)
	stayed := patchSub(t, h, owner, sub["id"].(string), `{"title":"Stay"}`, http.StatusOK)
	if stayed["folderId"] != refiled["folderId"] || stayed["title"] != "Stay" {
		t.Fatalf("omitted folder changed: %v", stayed)
	}

	before := getSub(t, h, owner, sub["id"].(string))
	long := patchRaw(t, h, owner, sub["id"].(string), `{"title":"`+strings.Repeat("a", 201)+`"}`)
	if code, msg := errorOf(t, long); code != http.StatusBadRequest || msg != "title is too long" {
		t.Fatalf("long title=%d %s", code, msg)
	}
	if after := getSub(t, h, owner, sub["id"].(string)); after["title"] != before["title"] || after["url"] != before["url"] || after["folderId"] != before["folderId"] {
		t.Fatalf("long title wrote: before=%v after=%v", before, after)
	}
	shared := getSub(t, h, owner, subscribe(t, h, owner, "https://example.com/shared-title-"+folder+".xml"))
	patchSub(t, h, owner, shared["id"].(string), `{"title":"Stay"}`, http.StatusOK)

	presentBefore := feedPresent(t, h, sub["feedName"].(string))
	badSite := patchRaw(t, h, owner, sub["id"].(string), `{"website":"not-a-url"}`)
	if code, msg := errorOf(t, badSite); code != http.StatusBadRequest || msg != "invalid website" {
		t.Fatalf("website=%d %s", code, msg)
	}
	badURL := patchRaw(t, h, owner, sub["id"].(string), `{"url":"not-a-url"}`)
	if code, msg := errorOf(t, badURL); code != http.StatusBadRequest || msg != "invalid url" {
		t.Fatalf("url=%d %s", code, msg)
	}
	if feedPresent(t, h, sub["feedName"].(string)) != presentBefore {
		t.Fatal("failed edit changed feed presence")
	}
	if after := getSub(t, h, owner, sub["id"].(string)); after["url"] != before["url"] || after["title"] != before["title"] {
		t.Fatalf("failed edit wrote: %v", after)
	}

	spelled := patchSub(t, h, owner, sub["id"].(string), `{"url":"`+sub["url"].(string)+`/"}`, http.StatusOK)
	if spelled["feedName"] != sub["feedName"] || spelled["normalizedUrl"] != sub["normalizedUrl"] || spelled["url"] != sub["url"].(string)+"/" {
		t.Fatalf("spelling=%v", spelled)
	}
	if _, err := h.Pool.Exec(ctx, `INSERT INTO items (feed_id, item_key, title) VALUES ($1, $2, 'kept-article')`, spelled["feedName"], "edit-"+folder); err != nil {
		t.Fatal(err)
	}
	arts := h.do(t, http.MethodGet, "/v1/articles?subscriptionId="+sub["id"].(string)+"&limit=10", owner, "")
	if !strings.Contains(readBody(t, arts), "kept-article") {
		t.Fatal("article missing after spelling change")
	}

	second := getSub(t, h, owner, subscribe(t, h, owner, "https://example.com/taken-"+folder+".xml"))
	conflict := patchRaw(t, h, owner, sub["id"].(string), `{"url":"`+second["url"].(string)+`","title":"Nope"}`)
	if code, msg := errorOf(t, conflict); code != http.StatusConflict || msg != "already followed" {
		t.Fatalf("conflict=%d %s", code, msg)
	}
	if after := getSub(t, h, owner, sub["id"].(string)); after["url"] != spelled["url"] || after["title"] != spelled["title"] || after["feedName"] != spelled["feedName"] || after["folderId"] != spelled["folderId"] {
		t.Fatalf("conflict wrote: %v", after)
	}

	sharedURL := "https://example.com/both-" + folder + ".xml"
	mine := getSub(t, h, owner, subscribe(t, h, owner, sharedURL))
	theirs := getSub(t, h, other, subscribe(t, h, other, sharedURL))
	if _, err := h.Pool.Exec(ctx, `INSERT INTO items (feed_id, item_key, title) VALUES ($1, $2, 'old-article')`, mine["feedName"], "old-"+folder); err != nil {
		t.Fatal(err)
	}
	nextURL := "https://example.com/next-" + folder + ".xml"
	nextNorm, nextName, err := urlhash.NameFromURL(nextURL)
	if err != nil {
		t.Fatal(err)
	}
	changed := patchSub(t, h, owner, mine["id"].(string), `{"url":"`+nextURL+`"}`, http.StatusOK)
	if changed["feedName"] != nextName {
		t.Fatalf("feed name=%v want %s", changed["feedName"], nextName)
	}
	mineArts := h.do(t, http.MethodGet, "/v1/articles?subscriptionId="+mine["id"].(string)+"&limit=10", owner, "")
	if strings.Contains(readBody(t, mineArts), "old-article") {
		t.Fatal("old article still listed")
	}
	still := getSub(t, h, other, theirs["id"].(string))
	if still["url"] != sharedURL || still["feedName"] != mine["feedName"] {
		t.Fatalf("other row changed: %v", still)
	}
	if !feedPresent(t, h, mine["feedName"].(string)) || !feedPresent(t, h, nextName) {
		t.Fatal("expected both feeds while the other person still follows")
	}
	del := h.do(t, http.MethodDelete, "/v1/subscriptions/"+theirs["id"].(string), other, "")
	if del.StatusCode != http.StatusNoContent {
		t.Fatalf("delete other=%d %s", del.StatusCode, readBody(t, del))
	}
	if feedPresent(t, h, mine["feedName"].(string)) {
		t.Fatal("old feed still present")
	}
	if !feedPresent(t, h, nextName) {
		t.Fatal("new feed missing")
	}
	_ = nextNorm

	solo := getSub(t, h, owner, subscribe(t, h, owner, "https://example.com/solo-"+folder+".xml"))
	soloNext := "https://example.com/solo-next-" + folder + ".xml"
	_, soloName, err := urlhash.NameFromURL(soloNext)
	if err != nil {
		t.Fatal(err)
	}
	patchSub(t, h, owner, solo["id"].(string), `{"url":"`+soloNext+`"}`, http.StatusOK)
	if feedPresent(t, h, solo["feedName"].(string)) || !feedPresent(t, h, soloName) {
		t.Fatal("solo address change left the wrong feed")
	}

	missing := patchRaw(t, h, owner, uuid.NewString(), `{"title":"x"}`)
	if code, msg := errorOf(t, missing); code != http.StatusNotFound || msg != "not found" {
		t.Fatalf("missing=%d %s", code, msg)
	}
	foreign := patchRaw(t, h, other, sub["id"].(string), `{"title":"x"}`)
	if code, msg := errorOf(t, foreign); code != http.StatusNotFound || msg != "not found" {
		t.Fatalf("foreign=%d %s", code, msg)
	}

	_, auth, _ := greaderLogin(t, h, owner, owner+"@example.com")
	labeled := patchSub(t, h, owner, sub["id"].(string), `{"title":"Listed","website":"https://listed.example/","folderId":"`+folder+`"}`, http.StatusOK)
	req, _ := http.NewRequest(http.MethodGet, h.Server.URL+"/reader/api/0/subscription/list", nil)
	req.Header.Set("Authorization", "GoogleLogin auth="+auth)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	list := readBody(t, resp)
	if resp.StatusCode != http.StatusOK || !strings.Contains(list, "Listed") || !strings.Contains(list, "https://listed.example/") || !strings.Contains(list, "Shelf") {
		t.Fatalf("greader list=%d %s", resp.StatusCode, list)
	}
	_ = labeled
	opml := h.do(t, http.MethodGet, "/reader/api/0/opml", owner, "")
	if opml.StatusCode != http.StatusNotFound {
		t.Fatalf("reader opml=%d %s", opml.StatusCode, readBody(t, opml))
	}
}

func patchSub(t *testing.T, h *harness, sub, id, body string, want int) map[string]any {
	t.Helper()
	resp := patchRaw(t, h, sub, id, body)
	if resp.StatusCode != want {
		t.Fatalf("patch=%d %s", resp.StatusCode, readBody(t, resp))
	}
	var m map[string]any
	_ = json.Unmarshal([]byte(readBody(t, resp)), &m)
	return m
}

func patchRaw(t *testing.T, h *harness, sub, id, body string) *http.Response {
	t.Helper()
	return h.do(t, http.MethodPatch, "/v1/subscriptions/"+id, sub, body)
}

func getSub(t *testing.T, h *harness, sub, id string) map[string]any {
	t.Helper()
	resp := h.do(t, http.MethodGet, "/v1/subscriptions/"+id, sub, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get=%d %s", resp.StatusCode, readBody(t, resp))
	}
	var m map[string]any
	_ = json.Unmarshal([]byte(readBody(t, resp)), &m)
	return m
}
