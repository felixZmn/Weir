package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/felix/weir/internal/urlhash"
	"github.com/google/uuid"
)

func TestOPMLImport(t *testing.T) {
	h := startHarness(t)
	owner := "opml-import-" + uuid.NewString()
	other := "opml-import-other-" + uuid.NewString()
	stamp := uuid.NewString()
	nestedURL := "https://example.com/world-" + stamp + ".xml"
	otherURL := "https://other.example/stay-" + stamp + ".xml"
	nested := `<opml version="2.0"><body><outline text="News"><outline text="World"><outline text="World" title="World" type="rss" xmlUrl="` + nestedURL + `" htmlUrl="https://example.com/"/></outline></outline></body></opml>`

	anon := h.doRaw(t, http.MethodPost, "/v1/opml/preview", "", nested)
	if anon.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anon=%d", anon.StatusCode)
	}
	_ = anon.Body.Close()

	otherSub := getSub(t, h, other, subscribe(t, h, other, otherURL))
	preview := postRaw(t, h, owner, "/v1/opml/preview", "application/xml", nested)
	body := readBody(t, preview)
	if preview.StatusCode != http.StatusOK {
		t.Fatalf("preview=%d %s", preview.StatusCode, body)
	}
	var summary map[string]any
	_ = json.Unmarshal([]byte(body), &summary)
	if summary["feedsToAdd"].(float64) != 1 || summary["foldersToCreate"].(float64) != 1 {
		t.Fatalf("summary=%v", summary)
	}
	plan := summary["plan"].(map[string]any)
	feeds := plan["feeds"].([]any)
	if feeds[0].(map[string]any)["folder"] != "News / World" {
		t.Fatalf("plan=%v", plan)
	}
	if n := countRows(t, h, owner); n != 0 {
		t.Fatalf("preview wrote %d", n)
	}
	norm, name, err := urlhash.NameFromURL(nestedURL)
	if err != nil {
		t.Fatal(err)
	}
	if feedPresent(t, h, name) {
		t.Fatal("preview created a feed")
	}
	_ = norm

	followedURL := "https://example.com/have-" + stamp + ".xml"
	have := getSub(t, h, owner, subscribe(t, h, owner, followedURL))
	haveFile := `<opml><body><outline text="Have" xmlUrl="` + followedURL + `"/><outline text="Fresh" xmlUrl="https://example.com/fresh-` + stamp + `.xml"/></body></opml>`
	again := postRaw(t, h, owner, "/v1/opml/preview", "application/xml", haveFile)
	againBody := readBody(t, again)
	if again.StatusCode != http.StatusOK {
		t.Fatalf("again=%d %s", again.StatusCode, againBody)
	}
	var againSummary map[string]any
	_ = json.Unmarshal([]byte(againBody), &againSummary)
	if againSummary["feedsAlreadyFollowed"].(float64) != 1 {
		t.Fatalf("already=%v", againSummary)
	}
	againPlan := againSummary["plan"].(map[string]any)
	for _, item := range againPlan["feeds"].([]any) {
		if item.(map[string]any)["url"] == followedURL {
			t.Fatal("followed feed is in the plan")
		}
	}
	if getSub(t, h, owner, have["id"].(string))["url"] != followedURL {
		t.Fatal("preview changed the stored feed")
	}

	big := postRaw(t, h, owner, "/v1/opml/preview", "application/xml", strings.Repeat("a", 1_048_577))
	if code, msg := errorOf(t, big); code != http.StatusBadRequest || msg != "file is larger than 1 MB" {
		t.Fatalf("size=%d %s", code, msg)
	}
	bad := postRaw(t, h, owner, "/v1/opml/preview", "text/plain", "not xml")
	if code, msg := errorOf(t, bad); code != http.StatusBadRequest || msg != "file is not an OPML subscription list" {
		t.Fatalf("not opml=%d %s", code, msg)
	}
	var many strings.Builder
	many.WriteString(`<opml><body>`)
	for i := 0; i < 2001; i++ {
		many.WriteString(fmt.Sprintf(`<outline text="F" xmlUrl="https://example.com/n-%s-%d.xml"/>`, stamp, i))
	}
	many.WriteString(`</body></opml>`)
	tooMany := postRaw(t, h, owner, "/v1/opml/preview", "application/xml", many.String())
	if code, msg := errorOf(t, tooMany); code != http.StatusBadRequest || msg != "file has more than 2000 feeds" {
		t.Fatalf("cap=%d %s", code, msg)
	}
	emptyFile := postRaw(t, h, owner, "/v1/opml/preview", "application/xml", `<opml><body></body></opml>`)
	if code, msg := errorOf(t, emptyFile); code != http.StatusBadRequest || msg != "file contains no feeds and no folders" {
		t.Fatalf("empty=%d %s", code, msg)
	}

	badSite := postRaw(t, h, owner, "/v1/opml/preview", "application/xml", `<opml><body><outline text="S" xmlUrl="https://example.com/site-`+stamp+`.xml" htmlUrl="ftp://example.com/"/></body></opml>`)
	siteBody := readBody(t, badSite)
	if badSite.StatusCode != http.StatusOK {
		t.Fatalf("site=%d %s", badSite.StatusCode, siteBody)
	}
	var siteSummary map[string]any
	_ = json.Unmarshal([]byte(siteBody), &siteSummary)
	siteFeed := siteSummary["plan"].(map[string]any)["feeds"].([]any)[0].(map[string]any)
	if _, ok := siteFeed["website"]; ok {
		t.Fatalf("website kept: %v", siteFeed)
	}

	imported := postRaw(t, h, owner, "/v1/opml/import", "application/json", mustJSON(plan))
	importedBody := readBody(t, imported)
	if imported.StatusCode != http.StatusOK {
		t.Fatalf("import=%d %s", imported.StatusCode, importedBody)
	}
	var result map[string]any
	_ = json.Unmarshal([]byte(importedBody), &result)
	if result["feedsAdded"].(float64) != 1 || result["foldersCreated"].(float64) != 1 {
		t.Fatalf("result=%v", result)
	}
	if getSub(t, h, other, otherSub["id"].(string))["url"] != otherURL {
		t.Fatal("other user changed")
	}
	ownerSubs := listSubs(t, h, owner)
	var added map[string]any
	for _, item := range ownerSubs {
		if item["url"] == nestedURL {
			added = item
		}
	}
	if added == nil || added["title"] != "World" || added["website"] != "https://example.com/" {
		t.Fatalf("added=%v", added)
	}
	if !feedPresent(t, h, added["feedName"].(string)) {
		t.Fatal("import did not ensure the feed")
	}

	reuseName := "News / World"
	foldersBefore := listFolders(t, h, owner)
	secondPlan := map[string]any{
		"folders": []string{reuseName},
		"feeds": []map[string]string{{
			"url":    "https://example.com/reuse-" + stamp + ".xml",
			"title":  "Reuse",
			"folder": reuseName,
		}},
	}
	reused := postRaw(t, h, owner, "/v1/opml/import", "application/json", mustJSON(secondPlan))
	if reused.StatusCode != http.StatusOK {
		t.Fatalf("reuse=%d %s", reused.StatusCode, readBody(t, reused))
	}
	_ = reused.Body.Close()
	if len(listFolders(t, h, owner)) != len(foldersBefore) {
		t.Fatal("reused folder was duplicated")
	}

	replay := postRaw(t, h, owner, "/v1/opml/import", "application/json", mustJSON(plan))
	if code, msg := errorOf(t, replay); code != http.StatusConflict || msg != "import did not complete" {
		t.Fatalf("replay=%d %s", code, msg)
	}
	if len(listSubs(t, h, owner)) != len(ownerSubs)+1 {
		t.Fatal("replay added feeds")
	}

	dupPlan := map[string]any{
		"folders": []string{},
		"feeds": []map[string]string{
			{"url": "https://example.com/dup-" + stamp + ".xml"},
			{"url": "https://example.com/dup-" + stamp + ".xml/"},
		},
	}
	dup := postRaw(t, h, owner, "/v1/opml/import", "application/json", mustJSON(dupPlan))
	if dup.StatusCode != http.StatusBadRequest {
		t.Fatalf("dup=%d %s", dup.StatusCode, readBody(t, dup))
	}
	_ = dup.Body.Close()
	longTitle := map[string]any{
		"folders": []string{},
		"feeds":   []map[string]string{{"url": "https://example.com/long-" + stamp + ".xml", "title": strings.Repeat("a", 201)}},
	}
	long := postRaw(t, h, owner, "/v1/opml/import", "application/json", mustJSON(longTitle))
	if code, msg := errorOf(t, long); code != http.StatusBadRequest || msg != "title is too long" {
		t.Fatalf("long=%d %s", code, msg)
	}
	huge := postRaw(t, h, owner, "/v1/opml/import", "application/json", `{"folders":[],"feeds":[{"url":"https://example.com/x.xml","title":"`+strings.Repeat("b", 2_097_152)+`"}]}`)
	if code, msg := errorOf(t, huge); code != http.StatusBadRequest || msg != "import is too large" {
		t.Fatalf("huge=%d %s", code, msg)
	}

	emptyPlan := postRaw(t, h, owner, "/v1/opml/import", "application/json", `{"folders":[],"feeds":[]}`)
	emptyBody := readBody(t, emptyPlan)
	if emptyPlan.StatusCode != http.StatusOK || !strings.Contains(emptyBody, `"feedsAdded":0`) {
		t.Fatalf("empty plan=%d %s", emptyPlan.StatusCode, emptyBody)
	}

	_, auth, _ := greaderLogin(t, h, owner, owner+"@example.com")
	req, _ := http.NewRequest(http.MethodGet, h.Server.URL+"/reader/api/0/subscription/list", nil)
	req.Header.Set("Authorization", "GoogleLogin auth="+auth)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	list := readBody(t, resp)
	if !strings.Contains(list, nestedURL) {
		t.Fatalf("sync list missing feed: %s", list)
	}
	reader := h.do(t, http.MethodGet, "/reader/api/0/opml", owner, "")
	if reader.StatusCode != http.StatusNotFound {
		t.Fatalf("reader opml=%d", reader.StatusCode)
	}
	_ = reader.Body.Close()

	conflictURL := "https://example.com/conflict-new-" + stamp + ".xml"
	conflictPlan := map[string]any{
		"folders": []string{},
		"feeds": []map[string]string{
			{"url": followedURL},
			{"url": conflictURL},
		},
	}
	_, conflictName, err := urlhash.NameFromURL(conflictURL)
	if err != nil {
		t.Fatal(err)
	}
	conflict := postRaw(t, h, owner, "/v1/opml/import", "application/json", mustJSON(conflictPlan))
	if code, msg := errorOf(t, conflict); code != http.StatusConflict || msg != "import did not complete" {
		t.Fatalf("conflict=%d %s", code, msg)
	}
	if feedPresent(t, h, conflictName) {
		t.Fatal("rolled back import left a feed")
	}
	for _, item := range listSubs(t, h, owner) {
		if item["url"] == conflictURL {
			t.Fatal("conflict inserted the new feed")
		}
	}
}

func TestOPMLRoundTrip(t *testing.T) {
	h := startHarness(t)
	a := "opml-a-" + uuid.NewString()
	b := "opml-b-" + uuid.NewString()
	stamp := uuid.NewString()
	folderID := createFolder(t, h, a, "Round")
	filed := getSub(t, h, a, subscribe(t, h, a, "https://alpha.example/feed-"+stamp+".xml"))
	patchSub(t, h, a, filed["id"].(string), `{"title":"Alpha","website":"https://alpha.example/","folderId":"`+folderID+`"}`, http.StatusOK)
	subscribe(t, h, a, "https://beta.example/feed-"+stamp+".xml")
	me := h.do(t, http.MethodGet, "/v1/me", a, "")
	var meBody map[string]any
	_ = json.Unmarshal([]byte(readBody(t, me)), &meBody)
	userID := meBody["user"].(map[string]any)["id"].(string)
	var itemID int64
	if err := h.Pool.QueryRow(context.Background(), `
INSERT INTO items (feed_id, item_key, title) VALUES ($1, 'round', 'secret') RETURNING id
`, filed["feedName"]).Scan(&itemID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Pool.Exec(context.Background(), `
INSERT INTO article_states (user_id, item_id, read, starred) VALUES ($1, $2, true, true)
`, userID, itemID); err != nil {
		t.Fatal(err)
	}

	exported := h.do(t, http.MethodGet, "/v1/opml", a, "")
	file := readBody(t, exported)
	if exported.StatusCode != http.StatusOK {
		t.Fatal(file)
	}
	preview := postRaw(t, h, b, "/v1/opml/preview", "application/xml", file)
	previewBody := readBody(t, preview)
	if preview.StatusCode != http.StatusOK {
		t.Fatalf("preview=%d %s", preview.StatusCode, previewBody)
	}
	var summary map[string]any
	_ = json.Unmarshal([]byte(previewBody), &summary)
	imported := postRaw(t, h, b, "/v1/opml/import", "application/json", mustJSON(summary["plan"]))
	if imported.StatusCode != http.StatusOK {
		t.Fatalf("import=%d %s", imported.StatusCode, readBody(t, imported))
	}
	_ = imported.Body.Close()
	var names []string
	for _, folder := range listFolders(t, h, b) {
		names = append(names, folder["name"].(string))
	}
	if len(names) != 1 || names[0] != "Round" {
		t.Fatalf("folders=%v", names)
	}
	got := map[string]map[string]any{}
	for _, item := range listSubs(t, h, b) {
		got[item["url"].(string)] = item
	}
	alpha := got["https://alpha.example/feed-"+stamp+".xml"]
	beta := got["https://beta.example/feed-"+stamp+".xml"]
	if alpha["title"] != "Alpha" || alpha["website"] != "https://alpha.example/" || alpha["folderId"] == nil {
		t.Fatalf("alpha=%v", alpha)
	}
	if beta["title"] != "beta.example" {
		t.Fatalf("beta=%v", beta)
	}
	if _, ok := beta["website"]; ok {
		t.Fatalf("beta website=%v", beta["website"])
	}
	bme := h.do(t, http.MethodGet, "/v1/me", b, "")
	var bBody map[string]any
	_ = json.Unmarshal([]byte(readBody(t, bme)), &bBody)
	bID := bBody["user"].(map[string]any)["id"].(string)
	var states int
	if err := h.Pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM article_states WHERE user_id = $1`, bID).Scan(&states); err != nil {
		t.Fatal(err)
	}
	if states != 0 {
		t.Fatalf("article states=%d", states)
	}
}

func TestOPMLImportHundred(t *testing.T) {
	h := startHarness(t)
	owner := "opml-100-" + uuid.NewString()
	stamp := uuid.NewString()
	feeds := make([]map[string]string, 100)
	for i := range feeds {
		feeds[i] = map[string]string{"url": fmt.Sprintf("https://hundred.example/%s/%d.xml", stamp, i)}
	}
	plan := map[string]any{"folders": []string{}, "feeds": feeds}
	start := time.Now()
	resp := postRaw(t, h, owner, "/v1/opml/import", "application/json", mustJSON(plan))
	elapsed := time.Since(start)
	body := readBody(t, resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("import=%d %s", resp.StatusCode, body)
	}
	if elapsed > 2*time.Minute {
		t.Fatalf("import took %s", elapsed)
	}
	var result map[string]any
	_ = json.Unmarshal([]byte(body), &result)
	if result["feedsAdded"].(float64) != 100 {
		t.Fatalf("added=%v", result)
	}
}

func postRaw(t *testing.T, h *harness, sub, path, contentType, body string) *http.Response {
	t.Helper()
	tok, err := h.OIDC.Token(sub)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, h.Server.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func countRows(t *testing.T, h *harness, sub string) int {
	t.Helper()
	return len(listSubs(t, h, sub)) + len(listFolders(t, h, sub))
}

func listSubs(t *testing.T, h *harness, sub string) []map[string]any {
	t.Helper()
	resp := h.do(t, http.MethodGet, "/v1/subscriptions", sub, "")
	var body struct {
		Items []map[string]any `json:"items"`
	}
	_ = json.Unmarshal([]byte(readBody(t, resp)), &body)
	return body.Items
}

func listFolders(t *testing.T, h *harness, sub string) []map[string]any {
	t.Helper()
	resp := h.do(t, http.MethodGet, "/v1/folders", sub, "")
	var body struct {
		Items []map[string]any `json:"items"`
	}
	_ = json.Unmarshal([]byte(readBody(t, resp)), &body)
	return body.Items
}
