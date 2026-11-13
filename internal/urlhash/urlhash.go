package urlhash

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"
)

// Normalize applies FR-003 rules: lowercase scheme/host, strip default ports,
// strip one trailing slash on path, preserve query, drop fragment.
func Normalize(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("parse url: %w", err)
	}
	if u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("url must be absolute with scheme and host")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", fmt.Errorf("scheme must be http or https")
	}
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	switch {
	case scheme == "http" && port == "80":
		port = ""
	case scheme == "https" && port == "443":
		port = ""
	}
	if port != "" {
		host = host + ":" + port
	}
	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}
	if len(path) > 1 && strings.HasSuffix(path, "/") {
		path = strings.TrimSuffix(path, "/")
	}
	out := scheme + "://" + host + path
	if u.RawQuery != "" {
		out += "?" + u.RawQuery
	}
	return out, nil
}

// Name returns a DNS-1123 Feed object name: feed- + 58 hex chars of SHA-256 (63 max).
func Name(normalized string) string {
	sum := sha256.Sum256([]byte(normalized))
	hexdig := hex.EncodeToString(sum[:])
	// "feed-" (5) + 58 = 63
	return "feed-" + hexdig[:58]
}

// NameFromURL normalizes then names.
func NameFromURL(raw string) (normalized string, name string, err error) {
	normalized, err = Normalize(raw)
	if err != nil {
		return "", "", err
	}
	return normalized, Name(normalized), nil
}
