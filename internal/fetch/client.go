package fetch

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Result is an HTTP fetch outcome.
type Result struct {
	StatusCode   int
	Body         []byte
	ETag         string
	LastModified string
	NotModified  bool
	CacheControl string
	Expires      string
	// RetryAfter is set only for 429 and 503. Success responses leave it zero
	// even when a Retry-After header is present.
	RetryAfter time.Duration
}

// StatusError is a non-2xx response. RetryAfter is set only for 429 and 503.
type StatusError struct {
	Status     int
	RetryAfter time.Duration
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("status %d", e.Status)
}

// Client fetches feed URLs with SSRF checks, size/timeout caps, and conditional GET.
type Client struct {
	HTTP       *http.Client
	Cfg        Config
	AllowCIDRs []string
	AllowHosts []string
}

func NewClient(cfg Config) *Client {
	c := &Client{
		Cfg: cfg,
	}
	c.HTTP = &http.Client{
		Timeout: cfg.FetchTimeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= c.Cfg.RedirectLimit {
				return fmt.Errorf("redirect limit exceeded")
			}
			if req.URL != nil {
				if err := ResolveAndCheck(req.URL.Host, c.AllowCIDRs, c.AllowHosts); err != nil {
					return fmt.Errorf("BlockedTarget: %w", err)
				}
			}
			return nil
		},
	}
	return c
}

// Get fetches urlStr, optionally with validators.
func (c *Client) Get(ctx context.Context, rawURL, etag, lastModified string) (*Result, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	if err := ResolveAndCheck(u.Host, c.AllowCIDRs, c.AllowHosts); err != nil {
		return nil, fmt.Errorf("BlockedTarget: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "weir-operator/0.1 (+https://github.com/felix/weir)")
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	if lastModified != "" {
		req.Header.Set("If-Modified-Since", lastModified)
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		msg := err.Error()
		switch {
		case strings.Contains(msg, "BlockedTarget"):
			return nil, fmt.Errorf("BlockedTarget: %s", msg)
		case strings.Contains(msg, "redirect limit"):
			return nil, fmt.Errorf("RedirectLimit: %s", msg)
		case strings.Contains(msg, "deadline") || strings.Contains(msg, "Timeout"):
			// Prefix stays capitalized: feed_controller.reasonFromErr matches "Timeout".
			return nil, fmt.Errorf("%s: %s", "Timeout", msg)
		default:
			return nil, fmt.Errorf("FetchFailed: %s", msg)
		}
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotModified {
		return &Result{
			StatusCode:   resp.StatusCode,
			NotModified:  true,
			ETag:         pick(resp.Header.Get("ETag"), etag),
			LastModified: pick(resp.Header.Get("Last-Modified"), lastModified),
			CacheControl: resp.Header.Get("Cache-Control"),
			Expires:      resp.Header.Get("Expires"),
		}, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &StatusError{
			Status:     resp.StatusCode,
			RetryAfter: serverWait(resp.StatusCode, resp.Header.Get("Retry-After"), time.Now()),
		}
	}

	limited := io.LimitReader(resp.Body, c.Cfg.MaxBodyBytes+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		return nil, fmt.Errorf("FetchFailed: %s", err.Error())
	}
	if int64(len(body)) > c.Cfg.MaxBodyBytes {
		return nil, fmt.Errorf("SizeLimit: response exceeds %d bytes", c.Cfg.MaxBodyBytes)
	}
	return &Result{
		StatusCode:   resp.StatusCode,
		Body:         body,
		ETag:         resp.Header.Get("ETag"),
		LastModified: resp.Header.Get("Last-Modified"),
		CacheControl: resp.Header.Get("Cache-Control"),
		Expires:      resp.Header.Get("Expires"),
	}, nil
}

func serverWait(status int, header string, now time.Time) time.Duration {
	if status != http.StatusTooManyRequests && status != http.StatusServiceUnavailable {
		return 0
	}
	d, ok := parseRetryAfter(header, now)
	if !ok {
		return 0
	}
	if d > 7*24*time.Hour {
		d = 7 * 24 * time.Hour
	}
	return d
}

func parseRetryAfter(header string, now time.Time) (time.Duration, bool) {
	header = strings.TrimSpace(header)
	if header == "" {
		return 0, false
	}
	if secs, err := strconv.Atoi(header); err == nil {
		if secs < 0 {
			return 0, false
		}
		return time.Duration(secs) * time.Second, true
	}
	when, err := http.ParseTime(header)
	if err != nil {
		return 0, false
	}
	d := when.Sub(now)
	if d < 0 {
		return 0, true
	}
	return d, true
}

// CacheInterval returns a usable cache lifetime from Cache-Control or Expires.
// max-age=0, no-cache, no-store, and a past or out-of-range Expires are not signals.
func CacheInterval(cacheControl, expires string, now time.Time) (time.Duration, bool) {
	var best time.Duration
	ok := false
	cc := strings.ToLower(cacheControl)
	if !strings.Contains(cc, "no-cache") && !strings.Contains(cc, "no-store") {
		if d, found := maxAge(cc); found && validCacheLifetime(d) {
			best = d
			ok = true
		}
	}
	if expires != "" {
		if when, err := http.ParseTime(expires); err == nil {
			d := when.Sub(now)
			if validCacheLifetime(d) && (!ok || d > best) {
				best = d
				ok = true
			}
		}
	}
	return best, ok
}

func maxAge(cacheControl string) (time.Duration, bool) {
	for _, part := range strings.Split(cacheControl, ",") {
		part = strings.TrimSpace(part)
		if !strings.HasPrefix(part, "max-age=") {
			continue
		}
		secs, err := strconv.Atoi(strings.TrimPrefix(part, "max-age="))
		if err != nil || secs < 0 {
			return 0, false
		}
		return time.Duration(secs) * time.Second, true
	}
	return 0, false
}

func validCacheLifetime(d time.Duration) bool {
	return d >= time.Minute && d <= 30*24*time.Hour
}

func pick(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
