package fetch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRedirectRechecksTarget(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://169.254.169.254/latest", http.StatusFound)
	}))
	defer srv.Close()
	c := NewClient(Defaults())
	c.AllowHosts = []string{"127.0.0.1"}
	_, err := c.Get(context.Background(), srv.URL, "", "")
	if err == nil || !strings.Contains(err.Error(), "BlockedTarget") {
		t.Fatalf("err %v", err)
	}
}

func TestRedirectAllowListedHost(t *testing.T) {
	var hits int
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits == 1 {
			http.Redirect(w, r, srv.URL+"/next", http.StatusFound)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	c := NewClient(Defaults())
	c.AllowHosts = []string{"127.0.0.1"}
	res, err := c.Get(context.Background(), srv.URL, "", "")
	if err != nil || string(res.Body) != "ok" {
		t.Fatalf("err %v body %v", err, res)
	}
}
