package fetch

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Result is an HTTP fetch outcome.
type Result struct {
	StatusCode   int
	Body         []byte
	ETag         string
	LastModified string
	NotModified  bool
}

// Client fetches feed URLs with SSRF checks, size/timeout caps, and conditional GET.
type Client struct {
	HTTP       *http.Client
	Cfg        Config
	HostLimit  *HostLimiter
	AllowCIDRs []string
	AllowHosts []string
}

func NewClient(cfg Config) *Client {
	return &Client{
		HTTP: &http.Client{
			Timeout: cfg.FetchTimeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= cfg.RedirectLimit {
					return fmt.Errorf("redirect limit exceeded")
				}
				return nil
			},
		},
		Cfg:       cfg,
		HostLimit: NewHostLimiter(cfg.PerHostInterval),
	}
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
	if err := c.HostLimit.Wait(ctx, u.Hostname()); err != nil {
		return nil, err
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

	start := time.Now()
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("FetchFailed: %w", err)
	}
	defer resp.Body.Close()
	_ = start

	if resp.StatusCode == http.StatusNotModified {
		return &Result{
			StatusCode:   resp.StatusCode,
			NotModified:  true,
			ETag:         pick(resp.Header.Get("ETag"), etag),
			LastModified: pick(resp.Header.Get("Last-Modified"), lastModified),
		}, nil
	}

	limited := io.LimitReader(resp.Body, c.Cfg.MaxBodyBytes+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		return nil, fmt.Errorf("FetchFailed: %w", err)
	}
	if int64(len(body)) > c.Cfg.MaxBodyBytes {
		return nil, fmt.Errorf("SizeLimit: response exceeds %d bytes", c.Cfg.MaxBodyBytes)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("FetchFailed: unexpected status %d", resp.StatusCode)
	}
	return &Result{
		StatusCode:   resp.StatusCode,
		Body:         body,
		ETag:         resp.Header.Get("ETag"),
		LastModified: resp.Header.Get("Last-Modified"),
	}, nil
}

func pick(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
