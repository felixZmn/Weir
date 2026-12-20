package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func greaderLogin(t *testing.T, h *harness, sub, email string) (bearer, auth, secret string) {
	t.Helper()
	tok, err := h.OIDC.TokenWithEmail(sub, email)
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest(http.MethodPost, h.Server.URL+"/v1/sync-credentials", strings.NewReader(`{"label":"t"}`))
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body := readBody(t, resp)
	if resp.StatusCode != 201 {
		t.Fatalf("mint %d %s", resp.StatusCode, body)
	}
	var minted map[string]any
	_ = json.Unmarshal([]byte(body), &minted)
	secret, _ = minted["secret"].(string)
	form := url.Values{"Email": {email}, "Passwd": {secret}}
	resp, err = http.PostForm(h.Server.URL+"/accounts/ClientLogin", form)
	if err != nil {
		t.Fatal(err)
	}
	loginBody := readBody(t, resp)
	if resp.StatusCode != 200 {
		t.Fatalf("login %d %s", resp.StatusCode, loginBody)
	}
	return tok, parseAuthLine(loginBody), secret
}

func greaderEditToken(t *testing.T, h *harness, auth string) string {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, h.Server.URL+"/reader/api/0/token", nil)
	req.Header.Set("Authorization", "GoogleLogin auth="+auth)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	tok := readBody(t, resp)
	if resp.StatusCode != 200 {
		t.Fatalf("token %d %s", resp.StatusCode, tok)
	}
	return tok
}

func TestGreaderSubscribeListUnread(t *testing.T) {
	h := startHarness(t)
	bearer, auth, _ := greaderLogin(t, h, "bob-greader", "bob@example.com")
	T := greaderEditToken(t, h, auth)

	feedURL := "https://example.com/greader-feed.xml"
	form := url.Values{
		"T":        {T},
		"quickadd": {feedURL},
	}
	req, _ := http.NewRequest(http.MethodPost, h.Server.URL+"/reader/api/0/subscription/quickadd", strings.NewReader(form.Encode()))
	req.Header.Set("Authorization", "GoogleLogin auth="+auth)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body := readBody(t, resp)
	if resp.StatusCode != 200 {
		t.Fatalf("quickadd %d %s", resp.StatusCode, body)
	}

	// native list should show subscription
	req, _ = http.NewRequest(http.MethodGet, h.Server.URL+"/v1/subscriptions", nil)
	req.Header.Set("Authorization", "Bearer "+bearer)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	native := readBody(t, resp)
	if !strings.Contains(native, feedURL) {
		t.Fatalf("native missing feed: %s", native)
	}

	req, _ = http.NewRequest(http.MethodGet, h.Server.URL+"/reader/api/0/subscription/list", nil)
	req.Header.Set("Authorization", "GoogleLogin auth="+auth)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	listBody := readBody(t, resp)
	if resp.StatusCode != 200 || !strings.Contains(listBody, feedURL) {
		t.Fatalf("list %d %s", resp.StatusCode, listBody)
	}

	req, _ = http.NewRequest(http.MethodGet, h.Server.URL+"/reader/api/0/unread-count", nil)
	req.Header.Set("Authorization", "GoogleLogin auth="+auth)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("unread %d", resp.StatusCode)
	}
}
