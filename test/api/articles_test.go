package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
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
	if _, err := h.Store.UpsertItems(context.Background(), []store.Item{{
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

func TestArticleSourceFilters(t *testing.T) {
	h := startHarness(t)
	suffix := strconv.FormatInt(time.Now().UnixNano(), 10)
	readerA := "filter-a-" + suffix
	readerB := "filter-b-" + suffix
	feedA := "https://example.com/source-a-" + suffix + ".xml"
	feedB := "https://example.com/source-b-" + suffix + ".xml"
	feedEmpty := "https://example.com/source-empty-" + suffix + ".xml"
	feedSecret := "https://example.com/source-secret-" + suffix + ".xml"
	nameA := feedIDFor(t, feedA)
	nameB := feedIDFor(t, feedB)
	nameSecret := feedIDFor(t, feedSecret)
	now := time.Now().UTC().Truncate(time.Second)
	older := now.Add(-2 * time.Hour)
	mid := now.Add(-time.Hour)
	mustItems(t, h, []store.Item{
		{FeedID: nameA, ItemKey: "a-old", Title: "A-old", PublishedAt: &older, ContentHTML: "<p>old</p>"},
		{FeedID: nameA, ItemKey: "a-new", Title: "A-new", PublishedAt: &now, ContentHTML: "<p>new</p>"},
		{FeedID: nameB, ItemKey: "b-mid", Title: "B-mid", PublishedAt: &mid, ContentHTML: "<p>mid</p>"},
		{FeedID: nameSecret, ItemKey: "secret", Title: "SECRET-B-ONLY", PublishedAt: &now, ContentHTML: "<p>secret</p>"},
	})

	subA := subscribe(t, h, readerA, feedA)
	subB := subscribe(t, h, readerA, feedB)
	_ = subscribe(t, h, readerA, feedEmpty)
	subSecret := subscribe(t, h, readerB, feedSecret)
	folderA := createFolder(t, h, readerA, "Folder A")
	folderB := createFolder(t, h, readerB, "Folder B")
	patchFolder(t, h, readerA, subA, &folderA)

	items, _, status, raw := listArts(t, h, readerA, "?subscriptionId="+subA)
	if status != http.StatusOK {
		t.Fatalf("subscription filter %d %s", status, raw)
	}
	if titles(items) != "A-new,A-old" {
		t.Fatalf("subscription order=%s", titles(items))
	}

	items, _, status, raw = listArts(t, h, readerA, "?folderId="+folderA)
	if status != http.StatusOK || titles(items) != "A-new,A-old" {
		t.Fatalf("folder filter %d %s", status, titles(items))
	}

	_, _, status, raw = listArts(t, h, readerA, "?subscriptionId="+subA+"&folderId="+folderA)
	if status != http.StatusBadRequest || !strings.Contains(raw, "invalid filter") {
		t.Fatalf("both=%d %s", status, raw)
	}
	_, _, status, raw = listArts(t, h, readerA, "?subscriptionId=not-a-uuid")
	if status != http.StatusBadRequest || !strings.Contains(raw, "invalid filter") {
		t.Fatalf("malformed=%d %s", status, raw)
	}

	_, _, status, raw = listArts(t, h, readerA, "?subscriptionId="+subSecret)
	if status != http.StatusNotFound || strings.Contains(raw, "SECRET-B-ONLY") {
		t.Fatalf("other sub=%d %s", status, raw)
	}
	_, _, status, raw = listArts(t, h, readerA, "?folderId="+folderB)
	if status != http.StatusNotFound || strings.Contains(raw, "SECRET-B-ONLY") {
		t.Fatalf("other folder=%d %s", status, raw)
	}

	emptyID := subscriptionID(t, h, readerA, feedEmpty)
	items, _, status, raw = listArts(t, h, readerA, "?subscriptionId="+emptyID)
	if status != http.StatusOK || len(items) != 0 {
		t.Fatalf("empty feed=%d %s", status, raw)
	}

	markReadTitle(t, h, readerA, "A-new")
	items, _, status, raw = listArts(t, h, readerA, "?subscriptionId="+subA+"&unread=true")
	if status != http.StatusOK || titles(items) != "A-old" {
		t.Fatalf("unread scoped=%d %s", status, titles(items))
	}

	page, next, status, raw := listArts(t, h, readerA, "?subscriptionId="+subA+"&limit=1")
	if status != http.StatusOK || titles(page) != "A-new" || next == "" {
		t.Fatalf("cursor page1=%s next=%s %s", titles(page), next, raw)
	}
	page, _, status, raw = listArts(t, h, readerA, "?subscriptionId="+subA+"&limit=1&cursor="+next)
	if status != http.StatusOK || titles(page) != "A-old" {
		t.Fatalf("cursor page2=%s %s", titles(page), raw)
	}

	items, _, status, raw = listArts(t, h, readerA, "")
	if status != http.StatusOK || !containsAll(titles(items), "A-new", "A-old", "B-mid") {
		t.Fatalf("library=%s", titles(items))
	}
	_ = subB
}

func TestArticleCursorOrder(t *testing.T) {
	h := startHarness(t)
	suffix := strconv.FormatInt(time.Now().UnixNano(), 10)
	reader := "cursor-" + suffix
	feed := "https://example.com/cursor-order-" + suffix + ".xml"
	name := feedIDFor(t, feed)
	same := time.Now().UTC().Truncate(time.Second)
	later := same.Add(time.Hour)
	mustItems(t, h, []store.Item{
		{FeedID: name, ItemKey: "same-1", Title: "Same-first", PublishedAt: &same},
	})
	mustItems(t, h, []store.Item{
		{FeedID: name, ItemKey: "same-2", Title: "Same-second", PublishedAt: &same},
	})
	mustItems(t, h, []store.Item{
		{FeedID: name, ItemKey: "dated", Title: "Dated", PublishedAt: &later},
		{FeedID: name, ItemKey: "undated", Title: "Undated"},
		{FeedID: name, ItemKey: "walk-old", Title: "Walk-old", PublishedAt: timePtr(same.Add(-2 * time.Hour))},
		{FeedID: name, ItemKey: "walk-mid", Title: "Walk-mid", PublishedAt: timePtr(same.Add(-time.Hour))},
	})
	_ = subscribe(t, h, reader, feed)

	page, next, status, raw := listArts(t, h, reader, "?limit=1")
	if status != http.StatusOK {
		t.Fatalf("list %d %s", status, raw)
	}
	seen := map[string]struct{}{}
	var ordered []string
	for {
		if len(page) != 1 {
			t.Fatalf("page=%s", titles(page))
		}
		title := page[0]["title"].(string)
		if _, ok := seen[title]; ok {
			t.Fatalf("duplicate %s", title)
		}
		seen[title] = struct{}{}
		ordered = append(ordered, title)
		if next == "" {
			break
		}
		page, next, status, raw = listArts(t, h, reader, "?limit=1&cursor="+next)
		if status != http.StatusOK {
			t.Fatalf("walk %d %s", status, raw)
		}
	}
	if len(seen) != 6 {
		t.Fatalf("walked %v", ordered)
	}
	if ordered[0] != "Dated" {
		t.Fatalf("newest should be Dated, got %v", ordered)
	}
	undatedAt := indexOf(ordered, "Undated")
	datedAt := indexOf(ordered, "Dated")
	if undatedAt < datedAt {
		t.Fatalf("null published_at sorted before dated: %v", ordered)
	}
	if indexOf(ordered, "Same-second") > indexOf(ordered, "Same-first") {
		t.Fatalf("same timestamp should be id DESC: %v", ordered)
	}
}

func feedIDFor(t *testing.T, raw string) string {
	t.Helper()
	_, name, err := urlhash.NameFromURL(raw)
	if err != nil {
		t.Fatal(err)
	}
	return "weir/" + name
}

func mustItems(t *testing.T, h *harness, items []store.Item) {
	t.Helper()
	if _, err := h.Store.UpsertItems(context.Background(), items); err != nil {
		t.Fatal(err)
	}
}

func subscribe(t *testing.T, h *harness, sub, rawURL string) string {
	t.Helper()
	resp := h.do(t, http.MethodPost, "/v1/subscriptions", sub, `{"url":"`+rawURL+`"}`)
	body := readBody(t, resp)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("subscribe %d %s", resp.StatusCode, body)
	}
	return jsonField(t, body, "id")
}

func subscriptionID(t *testing.T, h *harness, sub, rawURL string) string {
	t.Helper()
	resp := h.do(t, http.MethodGet, "/v1/subscriptions", sub, "")
	body := readBody(t, resp)
	var payload struct {
		Items []struct {
			ID  string `json:"id"`
			URL string `json:"url"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatal(err)
	}
	for _, item := range payload.Items {
		if item.URL == rawURL {
			return item.ID
		}
	}
	t.Fatalf("missing subscription %s", rawURL)
	return ""
}

func createFolder(t *testing.T, h *harness, sub, name string) string {
	t.Helper()
	resp := h.do(t, http.MethodPost, "/v1/folders", sub, `{"name":"`+name+`"}`)
	body := readBody(t, resp)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("folder %d %s", resp.StatusCode, body)
	}
	return jsonField(t, body, "id")
}

func patchFolder(t *testing.T, h *harness, sub, subscriptionID string, folderID *string) {
	t.Helper()
	body := `{"folderId":null}`
	if folderID != nil {
		body = `{"folderId":"` + *folderID + `"}`
	}
	resp := h.do(t, http.MethodPatch, "/v1/subscriptions/"+subscriptionID, sub, body)
	raw := readBody(t, resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("patch folder %d %s", resp.StatusCode, raw)
	}
}

func listArts(t *testing.T, h *harness, sub, query string) ([]map[string]any, string, int, string) {
	t.Helper()
	resp := h.do(t, http.MethodGet, "/v1/articles"+query, sub, "")
	raw := readBody(t, resp)
	var payload struct {
		Items      []map[string]any `json:"items"`
		NextCursor *string          `json:"nextCursor"`
	}
	if resp.StatusCode == http.StatusOK {
		if err := json.Unmarshal([]byte(raw), &payload); err != nil {
			t.Fatal(err)
		}
	}
	next := ""
	if payload.NextCursor != nil {
		next = *payload.NextCursor
	}
	return payload.Items, next, resp.StatusCode, raw
}

func markReadTitle(t *testing.T, h *harness, sub, title string) {
	t.Helper()
	items, _, status, raw := listArts(t, h, sub, "")
	if status != http.StatusOK {
		t.Fatal(raw)
	}
	for _, item := range items {
		if item["title"] == title {
			resp := h.do(t, http.MethodPatch, "/v1/articles/"+item["id"].(string)+"/state", sub, `{"read":true}`)
			out := readBody(t, resp)
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("mark read %d %s", resp.StatusCode, out)
			}
			return
		}
	}
	t.Fatalf("missing %s", title)
}

func titles(items []map[string]any) string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		if item["title"] == nil {
			out = append(out, "")
			continue
		}
		out = append(out, item["title"].(string))
	}
	return strings.Join(out, ",")
}

func jsonField(t *testing.T, body, key string) string {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		t.Fatal(err)
	}
	s, _ := m[key].(string)
	if s == "" {
		t.Fatalf("missing %s in %s", key, body)
	}
	return s
}

func containsAll(got string, want ...string) bool {
	for _, w := range want {
		if !strings.Contains(got, w) {
			return false
		}
	}
	return true
}

func indexOf(items []string, want string) int {
	for i, item := range items {
		if item == want {
			return i
		}
	}
	return -1
}

func timePtr(t time.Time) *time.Time { return &t }

func TestArticleTextSearch(t *testing.T) {
	h := startHarness(t)
	suffix := strconv.FormatInt(time.Now().UnixNano(), 10)
	readerA := "search-a-" + suffix
	readerB := "search-b-" + suffix
	feedA := "https://example.com/search-a-" + suffix + ".xml"
	feedB := "https://example.com/search-b-" + suffix + ".xml"
	feedOther := "https://example.com/search-other-" + suffix + ".xml"
	nameA := feedIDFor(t, feedA)
	nameB := feedIDFor(t, feedB)
	nameOther := feedIDFor(t, feedOther)
	now := time.Now().UTC().Truncate(time.Second)
	older := now.Add(-time.Hour)
	mustItems(t, h, []store.Item{
		{FeedID: nameA, ItemKey: "t1", Title: "Alpha UniqueTitle", PublishedAt: &now, ContentHTML: "<p>plain</p>"},
		{FeedID: nameA, ItemKey: "t2", Title: "Beta PHP Guide", PublishedAt: &older, ContentHTML: `<p><a href="https://example.com/wp-login.php">noise</a></p>`},
		{FeedID: nameA, ItemKey: "t3", Title: "Gamma 100%_done", PublishedAt: &older, ContentHTML: "<p>nope</p>"},
		{FeedID: nameA, ItemKey: "t5", Title: "Cooking tips", PublishedAt: &older, ContentHTML: `<p>See https://blog.example/post.php?id=1</p>`},
		{FeedID: nameB, ItemKey: "t4", Title: "Alpha UniqueTitle", PublishedAt: &now, ContentHTML: "<p>other feed</p>"},
		{FeedID: nameOther, ItemKey: "secret", Title: "Alpha UniqueTitle", PublishedAt: &now, ContentHTML: "<p>BodyUniqueToken</p>"},
	})

	subA := subscribe(t, h, readerA, feedA)
	subB := subscribe(t, h, readerA, feedB)
	_ = subscribe(t, h, readerB, feedOther)
	folderA := createFolder(t, h, readerA, "Search Folder")
	patchFolder(t, h, readerA, subA, &folderA)

	items, _, status, raw := listArts(t, h, readerA, "?folderId="+folderA+"&q=UniqueTitle")
	if status != http.StatusOK || titles(items) != "Alpha UniqueTitle" {
		t.Fatalf("folder title q %d %s %s", status, titles(items), raw)
	}

	items, _, status, raw = listArts(t, h, readerA, "?subscriptionId="+subA+"&q=php")
	if status != http.StatusOK || titles(items) != "Beta PHP Guide" {
		t.Fatalf("title-only php q should ignore .php URLs in body: %d %s %s", status, titles(items), raw)
	}

	folderItems, _, status, raw := listArts(t, h, readerA, "?folderId="+folderA+"&q=UniqueTitle")
	if status != http.StatusOK || len(folderItems) != 1 {
		t.Fatalf("pre unread %d %s", status, raw)
	}
	markResp := h.do(t, http.MethodPatch, "/v1/articles/"+folderItems[0]["id"].(string)+"/state", readerA, `{"read":true}`)
	_ = readBody(t, markResp)
	if markResp.StatusCode != http.StatusOK {
		t.Fatalf("mark folder hit %d", markResp.StatusCode)
	}
	items, _, status, raw = listArts(t, h, readerA, "?folderId="+folderA+"&q=UniqueTitle&unread=true")
	if status != http.StatusOK || len(items) != 0 {
		t.Fatalf("unread+q %d %s %s", status, titles(items), raw)
	}

	items, _, status, raw = listArts(t, h, readerA, "?q=UniqueTitle")
	if status != http.StatusOK || !containsAll(titles(items), "Alpha UniqueTitle") || strings.Contains(titles(items), "secret") {
		t.Fatalf("library q cross-user leak %d %s", status, titles(items))
	}
	items, _, status, raw = listArts(t, h, readerB, "?q=UniqueTitle")
	if status != http.StatusOK || titles(items) != "Alpha UniqueTitle" {
		t.Fatalf("B own match %d %s", status, titles(items))
	}

	items, _, status, raw = listArts(t, h, readerA, "?subscriptionId="+subA+"&q=%25_")
	if status != http.StatusOK || titles(items) != "Gamma 100%_done" {
		t.Fatalf("literal wildcards %d %s %s", status, titles(items), raw)
	}

	longQ := strings.Repeat("x", 201)
	_, _, status, raw = listArts(t, h, readerA, "?q="+longQ)
	if status != http.StatusBadRequest || !strings.Contains(raw, "invalid q") {
		t.Fatalf("long q %d %s", status, raw)
	}

	items, _, status, raw = listArts(t, h, readerA, "?folderId="+folderA+"&q=nomatch-zzz")
	if status != http.StatusOK || len(items) != 0 {
		t.Fatalf("empty match %d %s", status, raw)
	}

	page, next, status, raw := listArts(t, h, readerA, "?subscriptionId="+subA+"&q=a&limit=1")
	if status != http.StatusOK || len(page) != 1 || next == "" {
		t.Fatalf("search cursor p1 %d %s next=%s", status, titles(page), next)
	}
	page2, _, status, raw := listArts(t, h, readerA, "?subscriptionId="+subA+"&q=a&limit=1&cursor="+next)
	if status != http.StatusOK || len(page2) != 1 || page2[0]["title"] == page[0]["title"] {
		t.Fatalf("search cursor p2 %d %s %s", status, titles(page2), raw)
	}
	_ = subB
}
