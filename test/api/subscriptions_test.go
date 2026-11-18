package api_test

import (
	"encoding/json"
	"net/http"
	"testing"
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

func TestSubscribeInvalidURL(t *testing.T) {
	h := startHarness(t)
	resp := h.do(t, http.MethodPost, "/v1/subscriptions", "alice3", `{"url":"not-a-url"}`)
	if resp.StatusCode < 400 || resp.StatusCode >= 500 {
		t.Fatalf("expected 4xx got %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}
