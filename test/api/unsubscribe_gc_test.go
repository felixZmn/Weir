package api_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestUnsubscribeNonOwned404(t *testing.T) {
	h := startHarness(t)
	resp := h.do(t, http.MethodPost, "/v1/subscriptions", "gc-a", `{"url":"https://example.com/gc.xml"}`)
	var sub map[string]any
	_ = json.Unmarshal([]byte(readBody(t, resp)), &sub)
	id := sub["id"].(string)

	del := h.do(t, http.MethodDelete, "/v1/subscriptions/"+id, "gc-b", "")
	if del.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 got %d", del.StatusCode)
	}
	_ = del.Body.Close()
}

func TestUnsubscribeDeletesOwnRow(t *testing.T) {
	h := startHarness(t)
	url := "https://example.com/gc2.xml"
	r1 := h.do(t, http.MethodPost, "/v1/subscriptions", "gc-a2", `{"url":"`+url+`"}`)
	r2 := h.do(t, http.MethodPost, "/v1/subscriptions", "gc-b2", `{"url":"`+url+`"}`)
	var a, b map[string]any
	_ = json.Unmarshal([]byte(readBody(t, r1)), &a)
	_ = json.Unmarshal([]byte(readBody(t, r2)), &b)

	delA := h.do(t, http.MethodDelete, "/v1/subscriptions/"+a["id"].(string), "gc-a2", "")
	if delA.StatusCode != http.StatusNoContent {
		t.Fatalf("delA=%d", delA.StatusCode)
	}
	_ = delA.Body.Close()

	// B still has subscription (Feed GC needs Bridge+K8s — covered when Bridge non-nil in cluster)
	still := h.do(t, http.MethodGet, "/v1/subscriptions/"+b["id"].(string), "gc-b2", "")
	if still.StatusCode != http.StatusOK {
		t.Fatalf("b should remain: %d", still.StatusCode)
	}
	_ = still.Body.Close()

	delB := h.do(t, http.MethodDelete, "/v1/subscriptions/"+b["id"].(string), "gc-b2", "")
	if delB.StatusCode != http.StatusNoContent {
		t.Fatalf("delB=%d", delB.StatusCode)
	}
	_ = delB.Body.Close()
}
