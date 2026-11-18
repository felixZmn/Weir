package api_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestFoldersCRUDAndAssign(t *testing.T) {
	h := startHarness(t)
	fr := h.do(t, http.MethodPost, "/v1/folders", "fold-a", `{"name":"News"}`)
	if fr.StatusCode != http.StatusCreated {
		t.Fatalf("create folder=%d %s", fr.StatusCode, readBody(t, fr))
	}
	var folder map[string]any
	_ = json.Unmarshal([]byte(readBody(t, fr)), &folder)
	fid := folder["id"].(string)

	sr := h.do(t, http.MethodPost, "/v1/subscriptions", "fold-a", `{"url":"https://example.com/fold-feed.xml"}`)
	var sub map[string]any
	_ = json.Unmarshal([]byte(readBody(t, sr)), &sub)
	sid := sub["id"].(string)

	pr := h.do(t, http.MethodPatch, "/v1/subscriptions/"+sid, "fold-a", `{"folderId":"`+fid+`"}`)
	if pr.StatusCode != http.StatusOK {
		t.Fatalf("assign=%d %s", pr.StatusCode, readBody(t, pr))
	}
	_ = pr.Body.Close()

	foreign := h.do(t, http.MethodGet, "/v1/folders/"+fid, "fold-b", "")
	if foreign.StatusCode != http.StatusNotFound {
		t.Fatalf("foreign folder expected 404 got %d", foreign.StatusCode)
	}
	_ = foreign.Body.Close()

	dr := h.do(t, http.MethodDelete, "/v1/folders/"+fid, "fold-a", "")
	if dr.StatusCode != http.StatusNoContent {
		t.Fatalf("delete folder=%d", dr.StatusCode)
	}
	_ = dr.Body.Close()

	gr := h.do(t, http.MethodGet, "/v1/subscriptions/"+sid, "fold-a", "")
	var after map[string]any
	_ = json.Unmarshal([]byte(readBody(t, gr)), &after)
	if after["folderId"] != nil {
		t.Fatalf("expected unfiled, got %v", after["folderId"])
	}
}
