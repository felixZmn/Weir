package fetch

import (
	"context"
	"errors"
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

func TestStatusAndRetryAfter(t *testing.T) {
	t.Run("not found", func(t *testing.T) {
		for _, code := range []int{http.StatusNotFound, http.StatusGone} {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(code)
			}))
			c := testClient(srv)
			_, err := c.Get(context.Background(), srv.URL, "", "")
			srv.Close()
			var se *StatusError
			if !errors.As(err, &se) || se.Status != code {
				t.Fatalf("status %d: %v", code, err)
			}
		}
	})
	t.Run("retry after seconds", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Retry-After", "7200")
			w.WriteHeader(http.StatusTooManyRequests)
		}))
		defer srv.Close()
		_, err := testClient(srv).Get(context.Background(), srv.URL, "", "")
		var se *StatusError
		if !errors.As(err, &se) || se.RetryAfter != 7200*time.Second {
			t.Fatalf("%v", err)
		}
	})
	t.Run("retry after http date", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Retry-After", time.Now().Add(2*time.Hour).UTC().Format(http.TimeFormat))
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer srv.Close()
		_, err := testClient(srv).Get(context.Background(), srv.URL, "", "")
		var se *StatusError
		if !errors.As(err, &se) {
			t.Fatal(err)
		}
		delta := se.RetryAfter - 2*time.Hour
		if delta < -time.Second || delta > time.Second {
			t.Fatalf("retry after %s", se.RetryAfter)
		}
	})
	t.Run("503 without retry after", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer srv.Close()
		_, err := testClient(srv).Get(context.Background(), srv.URL, "", "")
		var se *StatusError
		if !errors.As(err, &se) || se.Status != http.StatusServiceUnavailable || se.RetryAfter != 0 {
			t.Fatalf("%v", err)
		}
	})
	t.Run("200 ignores retry after", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Retry-After", "7200")
			_, _ = w.Write([]byte(`<?xml version="1.0"?><rss version="2.0"><channel><title>t</title></channel></rss>`))
		}))
		defer srv.Close()
		res, err := testClient(srv).Get(context.Background(), srv.URL, "", "")
		if err != nil || res.RetryAfter != 0 {
			t.Fatalf("err=%v wait=%s", err, res.RetryAfter)
		}
	})
	t.Run("retry after capped at seven days", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Retry-After", "691200") // 8 days
			w.WriteHeader(http.StatusTooManyRequests)
		}))
		defer srv.Close()
		_, err := testClient(srv).Get(context.Background(), srv.URL, "", "")
		var se *StatusError
		if !errors.As(err, &se) || se.RetryAfter != 7*24*time.Hour {
			t.Fatalf("%v", err)
		}
	})
}

func TestCacheHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "max-age=120")
		w.Header().Set("Expires", time.Now().Add(time.Hour).UTC().Format(http.TimeFormat))
		if r.Header.Get("If-None-Match") == `"abc"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"abc"`)
		_, _ = w.Write([]byte(`<?xml version="1.0"?><rss version="2.0"><channel><title>t</title></channel></rss>`))
	}))
	defer srv.Close()
	c := testClient(srv)
	res, err := c.Get(context.Background(), srv.URL, "", "")
	if err != nil || res.CacheControl == "" || res.Expires == "" {
		t.Fatalf("%v %+v", err, res)
	}
	res, err = c.Get(context.Background(), srv.URL, res.ETag, "")
	if err != nil || !res.NotModified || res.CacheControl == "" || res.Expires == "" {
		t.Fatalf("304 %v %+v", err, res)
	}
	if d, ok := CacheInterval("max-age=0", "", time.Now()); ok || d != 0 {
		t.Fatalf("max-age 0: %s %v", d, ok)
	}
	if _, ok := CacheInterval("no-cache, max-age=3600", "", time.Now()); ok {
		t.Fatal("no-cache was a signal")
	}
	if _, ok := CacheInterval("no-store", "", time.Now()); ok {
		t.Fatal("no-store was a signal")
	}
	if _, ok := CacheInterval("", time.Now().Add(-time.Hour).UTC().Format(http.TimeFormat), time.Now()); ok {
		t.Fatal("past expires was a signal")
	}
	d, ok := CacheInterval("max-age=120", "", time.Now())
	if !ok || d != 2*time.Minute {
		t.Fatalf("max-age %s %v", d, ok)
	}
}

func testClient(srv *httptest.Server) *Client {
	cfg := Defaults()
	cfg.FetchTimeout = 5 * time.Second
	c := NewClient(cfg)
	c.AllowHosts = []string{"127.0.0.1", "localhost"}
	return c
}
