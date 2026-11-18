package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/felix/weir/internal/store"
	"github.com/felix/weir/internal/urlhash"
)

func TestArticlesPrivateFlagsAndFilters(t *testing.T) {
	h := startHarness(t)
	feedURL := "https://example.com/articles-feed.xml"
	_, feedName, err := urlhash.NameFromURL(feedURL)
	if err != nil {
		t.Fatal(err)
	}
	feedID := "weir/" + feedName
	now := time.Now().UTC()
	if err := h.Store.UpsertItems(context.Background(), []store.Item{{
		FeedID: feedID, ItemKey: "i1", Title: "One", ContentHTML: "<p>a</p>", PublishedAt: &now,
	}}); err != nil {
		t.Fatal(err)
	}

	body := `{"url":"` + feedURL + `"}`
	_ = readBody(t, h.do(t, http.MethodPost, "/v1/subscriptions", "reader-a", body))
	_ = readBody(t, h.do(t, http.MethodPost, "/v1/subscriptions", "reader-b", body))

	listA := h.do(t, http.MethodGet, "/v1/articles", "reader-a", "")
	var la map[string]any
	_ = json.Unmarshal([]byte(readBody(t, listA)), &la)
	items := la["items"].([]any)
	if len(items) < 1 {
		t.Fatal("expected articles")
	}
	art := items[0].(map[string]any)
	if art["read"].(bool) || art["starred"].(bool) {
		t.Fatal("default flags should be false")
	}
	id := art["id"].(string)

	patch := h.do(t, http.MethodPatch, "/v1/articles/"+id+"/state", "reader-a", `{"read":true,"starred":true}`)
	if patch.StatusCode != http.StatusOK {
		t.Fatalf("patch=%d %s", patch.StatusCode, readBody(t, patch))
	}
	_ = patch.Body.Close()

	listB := h.do(t, http.MethodGet, "/v1/articles", "reader-b", "")
	var lb map[string]any
	_ = json.Unmarshal([]byte(readBody(t, listB)), &lb)
	b0 := lb["items"].([]any)[0].(map[string]any)
	if b0["read"].(bool) || b0["starred"].(bool) {
		t.Fatal("B should not see A's flags")
	}

	unread := h.do(t, http.MethodGet, "/v1/articles?unread=true", "reader-a", "")
	var lu map[string]any
	_ = json.Unmarshal([]byte(readBody(t, unread)), &lu)
	if len(lu["items"].([]any)) != 0 {
		t.Fatal("A unread filter should exclude read item")
	}

	starred := h.do(t, http.MethodGet, "/v1/articles?starred=true", "reader-a", "")
	var ls map[string]any
	_ = json.Unmarshal([]byte(readBody(t, starred)), &ls)
	if len(ls["items"].([]any)) != 1 {
		t.Fatal("A starred filter should include item")
	}
}
