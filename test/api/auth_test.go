package api_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4/jwt"
)

func TestAuthFailures401(t *testing.T) {
	h := startHarness(t)

	resp := h.doRaw(t, http.MethodGet, "/v1/me", "", "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing token: %d", resp.StatusCode)
	}
	_ = resp.Body.Close()

	resp = h.doRaw(t, http.MethodGet, "/v1/me", "Bearer not-a-jwt", "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("bad jwt: %d", resp.StatusCode)
	}
	_ = resp.Body.Close()

	resp = h.do(t, http.MethodGet, "/v1/me", "exp-user", "", withExpiry(time.Now().Add(-time.Hour)))
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expired: %d body=%s", resp.StatusCode, readBody(t, resp))
	}

	resp = h.do(t, http.MethodGet, "/v1/me", "aud-user", "", withAudience("wrong-aud"))
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong aud: %d", resp.StatusCode)
	}
	_ = resp.Body.Close()

	resp = h.do(t, http.MethodGet, "/v1/me", "iss-user", "", withIssuer("http://evil.example"))
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong issuer: %d", resp.StatusCode)
	}
	_ = resp.Body.Close()

	resp = h.do(t, http.MethodGet, "/v1/me", "x", "", func(c *jwt.Claims) { c.Subject = "" })
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing sub: %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}
