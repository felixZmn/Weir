package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestFolderRename(t *testing.T) {
	h := startHarness(t)
	owner := "folder-rename-" + uuid.NewString()
	other := "folder-rename-other-" + uuid.NewString()

	fr := h.do(t, http.MethodPost, "/v1/folders", owner, `{"name":"News"}`)
	if fr.StatusCode != http.StatusCreated {
		t.Fatalf("create News=%d %s", fr.StatusCode, readBody(t, fr))
	}
	var news map[string]any
	_ = json.Unmarshal([]byte(readBody(t, fr)), &news)
	newsID := news["id"].(string)

	sr := h.do(t, http.MethodPost, "/v1/subscriptions", owner, `{"url":"https://example.com/folder-rename-`+newsID+`.xml","folderId":"`+newsID+`"}`)
	if sr.StatusCode != http.StatusCreated && sr.StatusCode != http.StatusOK {
		t.Fatalf("subscribe=%d %s", sr.StatusCode, readBody(t, sr))
	}
	var sub map[string]any
	_ = json.Unmarshal([]byte(readBody(t, sr)), &sub)
	subID := sub["id"].(string)

	world := h.do(t, http.MethodPost, "/v1/folders", owner, `{"name":"World"}`)
	if world.StatusCode != http.StatusCreated {
		t.Fatalf("create World=%d %s", world.StatusCode, readBody(t, world))
	}
	_ = world.Body.Close()

	lower := h.do(t, http.MethodPost, "/v1/folders", owner, `{"name":"news"}`)
	if lower.StatusCode != http.StatusCreated {
		t.Fatalf("create news=%d %s", lower.StatusCode, readBody(t, lower))
	}
	_ = lower.Body.Close()

	dup := h.do(t, http.MethodPatch, "/v1/folders/"+newsID, owner, `{"name":"World"}`)
	if code, msg := errorOf(t, dup); code != http.StatusBadRequest || msg != "name already used" {
		t.Fatalf("duplicate=%d %s", code, msg)
	}
	if got := folderName(t, h, owner, newsID); got != "News" {
		t.Fatalf("duplicate changed name to %q", got)
	}

	blank := h.do(t, http.MethodPatch, "/v1/folders/"+newsID, owner, `{"name":"  "}`)
	if code, msg := errorOf(t, blank); code != http.StatusBadRequest || msg != "name required" {
		t.Fatalf("blank=%d %s", code, msg)
	}
	if got := folderName(t, h, owner, newsID); got != "News" {
		t.Fatalf("blank changed name to %q", got)
	}

	tooLong := strings.Repeat("a", 201)
	longReq := h.do(t, http.MethodPatch, "/v1/folders/"+newsID, owner, `{"name":"`+tooLong+`"}`)
	if code, msg := errorOf(t, longReq); code != http.StatusBadRequest || msg != "name is too long" {
		t.Fatalf("long=%d %s", code, msg)
	}
	if got := folderName(t, h, owner, newsID); got != "News" {
		t.Fatalf("long changed name to %q", got)
	}

	accent := strings.Repeat("é", 200)
	okAccent := h.do(t, http.MethodPatch, "/v1/folders/"+newsID, owner, `{"name":"`+accent+`"}`)
	if okAccent.StatusCode != http.StatusOK {
		t.Fatalf("accent=%d %s", okAccent.StatusCode, readBody(t, okAccent))
	}
	_ = okAccent.Body.Close()
	if got := folderName(t, h, owner, newsID); got != accent {
		t.Fatalf("accent name=%q", got)
	}

	same := h.do(t, http.MethodPatch, "/v1/folders/"+newsID, owner, `{"name":"`+accent+`"}`)
	if same.StatusCode != http.StatusOK {
		t.Fatalf("same=%d %s", same.StatusCode, readBody(t, same))
	}
	var sameBody map[string]any
	_ = json.Unmarshal([]byte(readBody(t, same)), &sameBody)
	if sameBody["name"] != accent {
		t.Fatalf("same name=%v", sameBody["name"])
	}

	renamed := h.do(t, http.MethodPatch, "/v1/folders/"+newsID, owner, `{"name":"Renamed"}`)
	if renamed.StatusCode != http.StatusOK {
		t.Fatalf("rename=%d %s", renamed.StatusCode, readBody(t, renamed))
	}
	_ = renamed.Body.Close()
	if got := folderName(t, h, owner, newsID); got != "Renamed" {
		t.Fatalf("renamed=%q", got)
	}
	gotSub := h.do(t, http.MethodGet, "/v1/subscriptions/"+subID, owner, "")
	var subAfter map[string]any
	_ = json.Unmarshal([]byte(readBody(t, gotSub)), &subAfter)
	if subAfter["folderId"] != newsID {
		t.Fatalf("folderId changed: %v", subAfter["folderId"])
	}

	var userID string
	if err := h.Pool.QueryRow(context.Background(), `SELECT user_id FROM folders WHERE id = $1`, newsID).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	stored := strings.Repeat("b", 201)
	var longID string
	if err := h.Pool.QueryRow(context.Background(), `
INSERT INTO folders (id, user_id, name) VALUES ($1, $2, $3) RETURNING id
`, uuid.New(), userID, stored).Scan(&longID); err != nil {
		t.Fatal(err)
	}
	keep := h.do(t, http.MethodPatch, "/v1/folders/"+longID, owner, `{"name":"`+stored+`"}`)
	if keep.StatusCode != http.StatusOK {
		t.Fatalf("keep long=%d %s", keep.StatusCode, readBody(t, keep))
	}
	_ = keep.Body.Close()
	if got := folderName(t, h, owner, longID); got != stored {
		t.Fatalf("kept long=%q len %d", got, len(got))
	}
	otherLong := strings.Repeat("c", 201)
	reject := h.do(t, http.MethodPatch, "/v1/folders/"+longID, owner, `{"name":"`+otherLong+`"}`)
	if code, msg := errorOf(t, reject); code != http.StatusBadRequest || msg != "name is too long" {
		t.Fatalf("change long=%d %s", code, msg)
	}
	if got := folderName(t, h, owner, longID); got != stored {
		t.Fatalf("long name changed")
	}

	foreign := h.do(t, http.MethodPatch, "/v1/folders/"+newsID, other, `{"name":"Stolen"}`)
	if code, msg := errorOf(t, foreign); code != http.StatusNotFound || msg != "not found" {
		t.Fatalf("foreign=%d %s", code, msg)
	}
	if got := folderName(t, h, owner, newsID); got != "Renamed" {
		t.Fatalf("foreign changed name to %q", got)
	}
}

func errorOf(t *testing.T, resp *http.Response) (int, string) {
	t.Helper()
	body := readBody(t, resp)
	var m struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal([]byte(body), &m)
	return resp.StatusCode, m.Error
}

func folderName(t *testing.T, h *harness, sub, id string) string {
	t.Helper()
	resp := h.do(t, http.MethodGet, "/v1/folders/"+id, sub, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get folder=%d %s", resp.StatusCode, readBody(t, resp))
	}
	var m map[string]any
	_ = json.Unmarshal([]byte(readBody(t, resp)), &m)
	name, _ := m["name"].(string)
	return name
}
