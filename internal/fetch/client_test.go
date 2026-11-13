package fetch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestConditionalGET304(t *testing.T) {
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		if r.Header.Get("If-None-Match") == `"abc"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"abc"`)
		_, _ = w.Write([]byte(`<?xml version="1.0"?><rss version="2.0"><channel><title>t</title></channel></rss>`))
	}))
	defer srv.Close()

	cfg := Defaults()
	cfg.FetchTimeout = 5 * time.Second
	c := NewClient(cfg)
	c.AllowHosts = []string{"127.0.0.1", "localhost"}
	// httptest uses 127.0.0.1
	host := strings.TrimPrefix(srv.URL, "http://")
	if i := strings.Index(host, ":"); i > 0 {
		c.AllowHosts = append(c.AllowHosts, host[:i])
	}

	r1, err := c.Get(context.Background(), srv.URL, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if r1.NotModified || r1.ETag == "" {
		t.Fatalf("%+v", r1)
	}
	r2, err := c.Get(context.Background(), srv.URL, r1.ETag, "")
	if err != nil {
		t.Fatal(err)
	}
	if !r2.NotModified {
		t.Fatalf("expected 304, got %+v", r2)
	}
}

func TestSizeLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("a", 100)))
	}))
	defer srv.Close()
	cfg := Defaults()
	cfg.MaxBodyBytes = 10
	c := NewClient(cfg)
	c.AllowHosts = []string{"127.0.0.1"}
	_, err := c.Get(context.Background(), srv.URL, "", "")
	if err == nil || !strings.Contains(err.Error(), "SizeLimit") {
		t.Fatalf("expected SizeLimit, got %v", err)
	}
}
