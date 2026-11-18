package api_test

import (
	"encoding/json"
	"net/http"
	"sync"
	"testing"
)

func TestConcurrentLastUnsubscribe(t *testing.T) {
	h := startHarness(t)
	url := "https://example.com/gc-race.xml"
	r1 := h.do(t, http.MethodPost, "/v1/subscriptions", "gcr-a", `{"url":"`+url+`"}`)
	r2 := h.do(t, http.MethodPost, "/v1/subscriptions", "gcr-b", `{"url":"`+url+`"}`)
	var a, b map[string]any
	_ = json.Unmarshal([]byte(readBody(t, r1)), &a)
	_ = json.Unmarshal([]byte(readBody(t, r2)), &b)

	var wg sync.WaitGroup
	errs := make(chan int, 2)
	for _, pair := range []struct{ sub, id string }{
		{"gcr-a", a["id"].(string)},
		{"gcr-b", b["id"].(string)},
	} {
		wg.Add(1)
		go func(sub, id string) {
			defer wg.Done()
			resp := h.do(t, http.MethodDelete, "/v1/subscriptions/"+id, sub, "")
			errs <- resp.StatusCode
			_ = resp.Body.Close()
		}(pair.sub, pair.id)
	}
	wg.Wait()
	close(errs)
	for code := range errs {
		if code != http.StatusNoContent {
			t.Fatalf("expected 204 got %d", code)
		}
	}
}
