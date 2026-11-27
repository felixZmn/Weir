package api_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/felix/weir/internal/urlhash"
)

func TestSubscribeCreateListIdempotent(t *testing.T) {
	h := startHarness(t)
	body := `{"url":"https://example.com/feed.xml"}`
	resp := h.do(t, http.MethodPost, "/v1/subscriptions", "alice", body)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("create status=%d body=%s", resp.StatusCode, readBody(t, resp))
	}
	var sub map[string]any
	_ = json.Unmarshal([]byte(readBody(t, resp)), &sub)
	id := sub["id"].(string)

	resp2 := h.do(t, http.MethodPost, "/v1/subscriptions", "alice", body)
	var sub2 map[string]any
	b2 := readBody(t, resp2)
	_ = json.Unmarshal([]byte(b2), &sub2)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("idempotent expected 200 got %d %s", resp2.StatusCode, b2)
	}
	if sub2["id"] != id {
		t.Fatalf("idempotent id mismatch")
	}

	list := h.do(t, http.MethodGet, "/v1/subscriptions", "alice", "")
	var lr map[string]any
	_ = json.Unmarshal([]byte(readBody(t, list)), &lr)
	items := lr["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("list len=%d", len(items))
	}
}

func TestSubscribeTwoUsersSameURL(t *testing.T) {
	h := startHarness(t)
	body := `{"url":"https://example.com/shared-feed.xml"}`
	r1 := h.do(t, http.MethodPost, "/v1/subscriptions", "alice2", body)
	r2 := h.do(t, http.MethodPost, "/v1/subscriptions", "bob2", body)
	if r1.StatusCode >= 300 || r2.StatusCode >= 300 {
		t.Fatalf("status a=%d b=%d", r1.StatusCode, r2.StatusCode)
	}
	var a, b map[string]any
	_ = json.Unmarshal([]byte(readBody(t, r1)), &a)
	_ = json.Unmarshal([]byte(readBody(t, r2)), &b)
	if a["feedName"] != b["feedName"] {
		t.Fatalf("feed names differ: %v vs %v", a["feedName"], b["feedName"])
	}
	if a["id"] == b["id"] {
		t.Fatal("subscription ids should differ per user")
	}
}

func TestUnsubscribeKeepsSharedFeed(t *testing.T) {
	h := startHarness(t)
	raw := "https://example.com/gc-shared-" + strings.ReplaceAll(t.Name(), "/", "-") + ".xml"
	body := `{"url":"` + raw + `"}`
	a := decodeJSON(t, h.do(t, http.MethodPost, "/v1/subscriptions", "gc-keep-a", body))
	b := decodeJSON(t, h.do(t, http.MethodPost, "/v1/subscriptions", "gc-keep-b", body))
	feedName, _ := a["feedName"].(string)
	if feedName == "" || feedName != b["feedName"] {
		t.Fatalf("feed names a=%v b=%v", a["feedName"], b["feedName"])
	}
	del := h.do(t, http.MethodDelete, "/v1/subscriptions/"+a["id"].(string), "gc-keep-a", "")
	if del.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status=%d body=%s", del.StatusCode, readBody(t, del))
	}
	_ = del.Body.Close()
	if !feedPresent(t, h, feedName) {
		t.Fatal("shared feed was removed")
	}
}

func TestUnsubscribeLastFollowerDeletesFeed(t *testing.T) {
	h := startHarness(t)
	raw := "https://example.com/gc-last-" + strings.ReplaceAll(t.Name(), "/", "-") + ".xml"
	created := decodeJSON(t, h.do(t, http.MethodPost, "/v1/subscriptions", "gc-last", `{"url":"`+raw+`"}`))
	feedName, _ := created["feedName"].(string)
	del := h.do(t, http.MethodDelete, "/v1/subscriptions/"+created["id"].(string), "gc-last", "")
	if del.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status=%d body=%s", del.StatusCode, readBody(t, del))
	}
	_ = del.Body.Close()
	if feedPresent(t, h, feedName) {
		t.Fatal("feed remains after the last follower left")
	}
}

func TestPatchURLReleasesOldFeed(t *testing.T) {
	h := startHarness(t)
	safe := strings.ReplaceAll(t.Name(), "/", "-") + "-" + strings.ReplaceAll(time.Now().UTC().Format("150405.000000"), ".", "")
	oldURL := "https://example.com/gc-old-" + safe + ".xml"
	newURL := "https://example.com/gc-new-" + safe + ".xml"
	created := decodeJSON(t, h.do(t, http.MethodPost, "/v1/subscriptions", "gc-patch-"+safe, `{"url":"`+oldURL+`"}`))
	oldName, _ := created["feedName"].(string)
	patched := decodeJSON(t, h.do(t, http.MethodPatch, "/v1/subscriptions/"+created["id"].(string), "gc-patch-"+safe, `{"url":"`+newURL+`"}`))
	newName, _ := patched["feedName"].(string)
	_, want, err := urlhash.NameFromURL(newURL)
	if err != nil || newName != want {
		t.Fatalf("new feedName=%v want %s err=%v", newName, want, err)
	}
	if feedPresent(t, h, oldName) {
		t.Fatal("old feed remains")
	}
	if !feedPresent(t, h, newName) {
		t.Fatal("new feed missing")
	}
}

func decodeJSON(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	body := readBody(t, resp)
	if resp.StatusCode >= 300 {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestSubscribeInvalidURL(t *testing.T) {
	h := startHarness(t)
	resp := h.do(t, http.MethodPost, "/v1/subscriptions", "alice3", `{"url":"not-a-url"}`)
	if resp.StatusCode < 400 || resp.StatusCode >= 500 {
		t.Fatalf("expected 4xx got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}
