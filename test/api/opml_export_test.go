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

func TestOPMLExport(t *testing.T) {
	h := startHarness(t)
	owner := "opml-export-" + uuid.NewString()
	other := "opml-export-other-" + uuid.NewString()
	emptyUser := "opml-export-empty-" + uuid.NewString()

	none := h.doRaw(t, http.MethodGet, "/v1/opml", "", "")
	if none.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anon=%d", none.StatusCode)
	}
	_ = none.Body.Close()

	if resp := h.do(t, http.MethodPost, "/v1/folders", owner, `{"name":"Empty"}`); resp.StatusCode != http.StatusCreated {
		t.Fatalf("empty folder=%d %s", resp.StatusCode, readBody(t, resp))
	} else {
		_ = resp.Body.Close()
	}
	news := createFolder(t, h, owner, "News")
	filed := h.do(t, http.MethodPost, "/v1/subscriptions", owner, `{"url":"https://example.com/filed.xml","folderId":"`+news+`"}`)
	if filed.StatusCode != http.StatusCreated {
		t.Fatalf("filed=%d %s", filed.StatusCode, readBody(t, filed))
	}
	var filedSub map[string]any
	_ = json.Unmarshal([]byte(readBody(t, filed)), &filedSub)
	patched := patchSub(t, h, owner, filedSub["id"].(string), `{"title":"Example","website":"https://example.com/"}`, http.StatusOK)
	if patched["title"] != "Example" {
		t.Fatal(patched)
	}
	if resp := h.do(t, http.MethodPost, "/v1/subscriptions", owner, `{"url":"https://example.com/unfiled.xml"}`); resp.StatusCode != http.StatusCreated {
		t.Fatalf("unfiled=%d %s", resp.StatusCode, readBody(t, resp))
	} else {
		_ = resp.Body.Close()
	}
	secret := "https://other.example/secret-" + uuid.NewString() + ".xml"
	if resp := h.do(t, http.MethodPost, "/v1/subscriptions", other, `{"url":"`+secret+`"}`); resp.StatusCode != http.StatusCreated {
		t.Fatalf("other=%d %s", resp.StatusCode, readBody(t, resp))
	} else {
		_ = resp.Body.Close()
	}

	resp := h.do(t, http.MethodGet, "/v1/opml", owner, "")
	body := readBody(t, resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("export=%d %s", resp.StatusCode, body)
	}
	if !strings.Contains(resp.Header.Get("Content-Type"), "text/x-opml") {
		t.Fatalf("type=%s", resp.Header.Get("Content-Type"))
	}
	if got := resp.Header.Get("Content-Disposition"); got != `attachment; filename="weir-subscriptions.opml"` {
		t.Fatalf("disposition=%s", got)
	}
	if !strings.HasPrefix(body, `<opml version="2.0">`) || !strings.Contains(body, "<title>Weir subscriptions</title>") {
		t.Fatalf("body=%s", body)
	}
	if !strings.Contains(body, `text="Empty"`) || !strings.Contains(body, `text="News"`) {
		t.Fatalf("folders=%s", body)
	}
	if !strings.Contains(body, `xmlUrl="https://example.com/filed.xml"`) || !strings.Contains(body, `htmlUrl="https://example.com/"`) {
		t.Fatalf("filed=%s", body)
	}
	if !strings.Contains(body, `text="Example"`) || !strings.Contains(body, `xmlUrl="https://example.com/unfiled.xml"`) {
		t.Fatalf("feeds=%s", body)
	}
	if strings.Contains(body, secret) || strings.Contains(body, "kept-article") {
		t.Fatal(body)
	}
	if strings.Index(body, `text="News"`) > strings.Index(body, `xmlUrl="https://example.com/unfiled.xml"`) {
		t.Fatalf("unfiled before folder: %s", body)
	}

	empty := h.do(t, http.MethodGet, "/v1/opml", emptyUser, "")
	emptyBody := readBody(t, empty)
	if empty.StatusCode != http.StatusOK || !strings.Contains(emptyBody, "<body></body>") || strings.Contains(emptyBody, "<outline") {
		t.Fatalf("empty=%d %s", empty.StatusCode, emptyBody)
	}
}

func TestOPMLExportFiveHundred(t *testing.T) {
	h := startHarness(t)
	owner := "opml-500-" + uuid.NewString()
	me := h.do(t, http.MethodGet, "/v1/me", owner, "")
	var meBody map[string]any
	_ = json.Unmarshal([]byte(readBody(t, me)), &meBody)
	userID := meBody["user"].(map[string]any)["id"].(string)
	ctx := context.Background()
	for i := 0; i < 500; i++ {
		raw := fmt.Sprintf("https://bulk.example/%s/%d.xml", owner, i)
		norm, name, err := urlhash.NameFromURL(raw)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := h.Pool.Exec(ctx, `
INSERT INTO subscriptions (id, user_id, url, normalized_url, feed_name, created_at)
VALUES ($1, $2, $3, $4, $5, NOW())
`, uuid.New(), userID, raw, norm, name); err != nil {
			t.Fatal(err)
		}
	}
	start := time.Now()
	resp := h.do(t, http.MethodGet, "/v1/opml", owner, "")
	elapsed := time.Since(start)
	body := readBody(t, resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("export=%d", resp.StatusCode)
	}
	if elapsed > 10*time.Second {
		t.Fatalf("export took %s", elapsed)
	}
	if strings.Count(body, "xmlUrl=") != 500 {
		t.Fatalf("xmlUrl count=%d", strings.Count(body, "xmlUrl="))
	}
}
