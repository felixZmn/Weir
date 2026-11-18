package api_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestCrossUserReturns404(t *testing.T) {
	h := startHarness(t)
	resp := h.do(t, http.MethodPost, "/v1/subscriptions", "iso-a", `{"url":"https://example.com/iso.xml"}`)
	var sub map[string]any
	_ = json.Unmarshal([]byte(readBody(t, resp)), &sub)
	id := sub["id"].(string)

	get := h.do(t, http.MethodGet, "/v1/subscriptions/"+id, "iso-b", "")
	if get.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 got %d", get.StatusCode)
	}
	_ = get.Body.Close()

	del := h.do(t, http.MethodDelete, "/v1/subscriptions/"+id, "iso-b", "")
	if del.StatusCode != http.StatusNotFound {
		t.Fatalf("delete expected 404 got %d", del.StatusCode)
	}
	_ = del.Body.Close()

	// still owned by A
	still := h.do(t, http.MethodGet, "/v1/subscriptions/"+id, "iso-a", "")
	if still.StatusCode != http.StatusOK {
		t.Fatalf("owner get=%d", still.StatusCode)
	}
	_ = still.Body.Close()
}
