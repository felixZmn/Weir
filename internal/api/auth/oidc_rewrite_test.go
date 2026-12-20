package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRewritingClientKeepsIssuerHost(t *testing.T) {
	var gotHost, gotProto string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHost = r.Host
		gotProto = r.Header.Get("X-Forwarded-Proto")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	client, err := rewritingClient("https://idp.example.test/application/o/weir/", srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodGet, "https://idp.example.test/application/o/weir/.well-known/openid-configuration", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if gotHost != "idp.example.test" {
		t.Fatalf("host %q", gotHost)
	}
	if gotProto != "https" {
		t.Fatalf("proto %q", gotProto)
	}
}
