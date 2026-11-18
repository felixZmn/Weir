package api_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestMeProvisionsAndReuses(t *testing.T) {
	h := startHarness(t)
	resp := h.do(t, http.MethodGet, "/v1/me", "user-a", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.StatusCode, readBody(t, resp))
	}
	var first map[string]any
	if err := json.Unmarshal([]byte(readBody(t, resp)), &first); err != nil {
		t.Fatal(err)
	}
	user := first["user"].(map[string]any)
	id1 := user["id"].(string)
	if user["sub"] != "user-a" {
		t.Fatalf("sub=%v", user["sub"])
	}
	if int(first["subscriptionCount"].(float64)) != 0 || int(first["folderCount"].(float64)) != 0 {
		t.Fatalf("expected empty workspace: %v", first)
	}

	resp2 := h.do(t, http.MethodGet, "/v1/me", "user-a", "")
	var second map[string]any
	_ = json.Unmarshal([]byte(readBody(t, resp2)), &second)
	id2 := second["user"].(map[string]any)["id"].(string)
	if id1 != id2 {
		t.Fatalf("user id changed: %s vs %s", id1, id2)
	}
}

func TestMeContractFields(t *testing.T) {
	h := startHarness(t)
	resp := h.do(t, http.MethodGet, "/v1/me", "contract-user", "")
	body := readBody(t, resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"user", "subscriptionCount", "folderCount"} {
		if _, ok := m[k]; !ok {
			t.Fatalf("missing field %s", k)
		}
	}
	u := m["user"].(map[string]any)
	for _, k := range []string{"id", "sub"} {
		if _, ok := u[k]; !ok {
			t.Fatalf("missing user.%s", k)
		}
	}
}
