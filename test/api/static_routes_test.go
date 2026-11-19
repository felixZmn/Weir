package api_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestStaticRoutesDoNotSwallowAPI(t *testing.T) {
	h := startHarness(t)

	health := h.doRaw(t, http.MethodGet, "/healthz", "", "")
	healthBody := readBody(t, health)
	if health.StatusCode != http.StatusOK || healthBody != "ok" {
		t.Fatalf("healthz=%d %q", health.StatusCode, healthBody)
	}

	userInfo := h.doRaw(t, http.MethodGet, "/reader/api/0/user-info", "", "")
	userBody := readBody(t, userInfo)
	if strings.Contains(userBody, "csp-nonce") || strings.Contains(userBody, "<html") {
		t.Fatalf("user-info was replaced by index.html: %s", userBody)
	}

	articles := h.doRaw(t, http.MethodGet, "/v1/articles", "", "")
	artBody := readBody(t, articles)
	if articles.StatusCode != http.StatusUnauthorized {
		t.Fatalf("articles=%d %s", articles.StatusCode, artBody)
	}
	if !strings.Contains(articles.Header.Get("Content-Type"), "application/json") {
		t.Fatalf("content-type=%s", articles.Header.Get("Content-Type"))
	}
	if strings.Contains(artBody, "<html") || strings.Contains(artBody, "csp-nonce") {
		t.Fatalf("articles body was html: %s", artBody)
	}

	pageReq, err := http.NewRequest(http.MethodGet, h.Server.URL+"/", nil)
	if err != nil {
		t.Fatal(err)
	}
	pageReq.Header.Set("Accept", "text/html")
	page, err := http.DefaultClient.Do(pageReq)
	if err != nil {
		t.Fatal(err)
	}
	pageBody := readBody(t, page)
	csp := page.Header.Get("Content-Security-Policy")
	if !strings.Contains(pageBody, `name="csp-nonce"`) {
		t.Fatalf("index missing nonce meta: %s", pageBody)
	}
	if !strings.Contains(csp, "script-src 'self'") || strings.Contains(csp, "unsafe-inline") || strings.Contains(csp, "unsafe-eval") {
		t.Fatalf("csp=%s", csp)
	}
	if strings.Contains(csp, "style-src-attr") {
		t.Fatalf("csp set style-src-attr: %s", csp)
	}
	if !strings.Contains(csp, "style-src 'self' 'nonce-") {
		t.Fatalf("csp=%s", csp)
	}
	if page.Header.Get("Cache-Control") != "no-cache" {
		t.Fatalf("index cache=%s", page.Header.Get("Cache-Control"))
	}
}
