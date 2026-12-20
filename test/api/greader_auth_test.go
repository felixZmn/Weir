package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestGreaderClientLoginAndRevoke(t *testing.T) {
	h := startHarness(t)
	email := "alice@example.com"
	tok, err := h.OIDC.TokenWithEmail("alice-greader", email)
	if err != nil {
		t.Fatal(err)
	}

	// mint sync credential
	req, _ := http.NewRequest(http.MethodPost, h.Server.URL+"/v1/sync-credentials", strings.NewReader(`{"label":"phone"}`))
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body := readBody(t, resp)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("mint %d %s", resp.StatusCode, body)
	}
	var minted map[string]any
	if err := json.Unmarshal([]byte(body), &minted); err != nil {
		t.Fatal(err)
	}
	secret, _ := minted["secret"].(string)
	credID, _ := minted["id"].(string)
	if secret == "" || credID == "" {
		t.Fatal("missing secret/id")
	}

	// list omits secret
	req, _ = http.NewRequest(http.MethodGet, h.Server.URL+"/v1/sync-credentials", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	listBody := readBody(t, resp)
	if strings.Contains(listBody, secret) {
		t.Fatal("list leaked secret")
	}

	// ClientLogin success
	form := url.Values{"Email": {email}, "Passwd": {secret}, "service": {"reader"}}
	resp, err = http.PostForm(h.Server.URL+"/accounts/ClientLogin", form)
	if err != nil {
		t.Fatal(err)
	}
	loginBody := readBody(t, resp)
	// FreshRSS/FeedMe shape: SID + Auth only (no LSID / expires_in required).
	if resp.StatusCode != 200 || !strings.Contains(loginBody, "Auth=") || !strings.Contains(loginBody, "SID=") {
		t.Fatalf("login %d %s", resp.StatusCode, loginBody)
	}
	auth := parseAuthLine(loginBody)
	if auth == "" || !strings.Contains(auth, "/") {
		t.Fatalf("Auth should be id/hex for FeedMe, got %q", auth)
	}

	// FreshRSS-style base path alias (same handlers)
	resp, err = http.PostForm(h.Server.URL+"/api/greader.php/accounts/ClientLogin", form)
	if err != nil {
		t.Fatal(err)
	}
	aliasBody := readBody(t, resp)
	if resp.StatusCode != 200 || !strings.Contains(aliasBody, "Auth=") {
		t.Fatalf("greader.php alias login %d %s", resp.StatusCode, aliasBody)
	}

	// token endpoint
	req, _ = http.NewRequest(http.MethodGet, h.Server.URL+"/reader/api/0/token", nil)
	req.Header.Set("Authorization", "GoogleLogin auth="+auth)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	tBody := readBody(t, resp)
	if resp.StatusCode != 200 || len(tBody) != 57 {
		t.Fatalf("token %d len=%d body=%q", resp.StatusCode, len(tBody), tBody)
	}

	// wrong email
	form = url.Values{"Email": {"other@example.com"}, "Passwd": {secret}}
	resp, err = http.PostForm(h.Server.URL+"/accounts/ClientLogin", form)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode == 200 {
		t.Fatal("wrong email should fail")
	}

	// revoke
	req, _ = http.NewRequest(http.MethodDelete, h.Server.URL+"/v1/sync-credentials/"+credID, nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("revoke %d", resp.StatusCode)
	}

	// old Auth dead
	req, _ = http.NewRequest(http.MethodGet, h.Server.URL+"/reader/api/0/token", nil)
	req.Header.Set("Authorization", "GoogleLogin auth="+auth)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode == 200 {
		t.Fatal("revoked session should fail")
	}
}

func parseAuthLine(body string) string {
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "Auth=") {
			return strings.TrimPrefix(line, "Auth=")
		}
	}
	return ""
}
