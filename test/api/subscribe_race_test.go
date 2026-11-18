package api_test

import (
	"encoding/json"
	"net/http"
	"sync"
	"testing"
)

func TestConcurrentSubscribeSameURL(t *testing.T) {
	h := startHarness(t)
	url := "https://example.com/race-feed.xml"
	body := `{"url":"` + url + `"}`
	var wg sync.WaitGroup
	names := make(chan string, 2)
	for _, sub := range []string{"race-a", "race-b"} {
		wg.Add(1)
		go func(s string) {
			defer wg.Done()
			resp := h.do(t, http.MethodPost, "/v1/subscriptions", s, body)
			var m map[string]any
			_ = json.Unmarshal([]byte(readBody(t, resp)), &m)
			if resp.StatusCode >= 300 {
				t.Errorf("status=%d", resp.StatusCode)
				return
			}
			names <- m["feedName"].(string)
		}(sub)
	}
	wg.Wait()
	close(names)
	var first string
	for n := range names {
		if first == "" {
			first = n
			continue
		}
		if n != first {
			t.Fatalf("feed names diverged: %s vs %s", first, n)
		}
	}
}
