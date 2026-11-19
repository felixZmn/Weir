package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/felix/weir/internal/api/httpserver"
)

func TestConfigUnauthenticated(t *testing.T) {
	h := startHarness(t)
	resp := h.doRaw(t, http.MethodGet, "/v1/config", "", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d %s", resp.StatusCode, readBody(t, resp))
	}
	body := readBody(t, resp)
	var cfg map[string]string
	if err := json.Unmarshal([]byte(body), &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg["issuer"] != h.OIDC.Issuer || cfg["audience"] != h.Aud {
		t.Fatalf("config=%s", body)
	}
	if cfg["clientId"] != h.Aud {
		t.Fatalf("empty client id should fall back to audience, got %q", cfg["clientId"])
	}
	for _, secret := range []string{"discoveryURL", "rewriteBase", "client_secret", "secret"} {
		if strings.Contains(body, secret) {
			t.Fatalf("config leaked %s: %s", secret, body)
		}
	}

	srv := httptest.NewServer(httpserver.NewRouter(httpserver.Deps{
		Store: h.Store, Verifier: h.Verifier, Bridge: h.Bridge,
		Issuer: h.OIDC.Issuer, Audience: h.Aud, ClientID: "public-reader",
	}))
	t.Cleanup(srv.Close)
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/v1/config", nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	raw := readBody(t, got)
	var override map[string]string
	if err := json.Unmarshal([]byte(raw), &override); err != nil {
		t.Fatal(err)
	}
	if override["clientId"] != "public-reader" || override["audience"] != h.Aud {
		t.Fatalf("override=%s", raw)
	}
}
