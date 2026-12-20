package httpserver

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"time"
)

func mountWeb(r interface{ NotFound(http.HandlerFunc) }, assets fs.FS, origins []string) {
	h := &webHandler{assets: assets, origins: origins, indexHTML: readIndex(assets)}
	r.NotFound(h.ServeHTTP)
}

func readIndex(assets fs.FS) []byte {
	b, err := fs.ReadFile(assets, "index.html")
	if err != nil {
		return []byte("<!doctype html><meta name=\"csp-nonce\" content=\"\">")
	}
	return b
}

type webHandler struct {
	assets    fs.FS
	origins   []string
	indexHTML []byte
}

func (h *webHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.NotFound(w, r)
		return
	}
	if reservedPath(r.URL.Path) {
		http.NotFound(w, r)
		return
	}
	rel := strings.TrimPrefix(r.URL.Path, "/")
	if rel == "" || rel == "index.html" {
		h.serveIndex(w)
		return
	}
	if strings.Contains(rel, "..") {
		http.NotFound(w, r)
		return
	}
	f, err := h.assets.Open(rel)
	if err == nil {
		defer func() { _ = f.Close() }()
		st, statErr := f.Stat()
		if statErr == nil && !st.IsDir() {
			if strings.HasPrefix(r.URL.Path, "/assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			rs, ok := f.(io.ReadSeeker)
			if !ok {
				b, readErr := io.ReadAll(f)
				if readErr != nil {
					http.NotFound(w, r)
					return
				}
				http.ServeContent(w, r, st.Name(), st.ModTime(), strings.NewReader(string(b)))
				return
			}
			http.ServeContent(w, r, st.Name(), st.ModTime(), rs)
			return
		}
	}
	if acceptsHTML(r) {
		h.serveIndex(w)
		return
	}
	http.NotFound(w, r)
}

func (h *webHandler) serveIndex(w http.ResponseWriter) {
	nonce := newNonce()
	body := injectNonce(h.indexHTML, nonce)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Security-Policy", contentSecurityPolicy(nonce, h.origins))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func reservedPath(path string) bool {
	for _, p := range []string{"/v1", "/healthz", "/metrics", "/accounts", "/reader", "/api/greader.php"} {
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}

func acceptsHTML(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "text/html")
}

func newNonce() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return hex.EncodeToString([]byte(time.Now().UTC().Format(time.RFC3339Nano)))
	}
	return hex.EncodeToString(b)
}

func injectNonce(html []byte, nonce string) []byte {
	const open = `<meta name="csp-nonce" content="`
	s := string(html)
	i := strings.Index(s, open)
	if i < 0 {
		return html
	}
	j := strings.Index(s[i+len(open):], `"`)
	if j < 0 {
		return html
	}
	return []byte(s[:i+len(open)] + nonce + s[i+len(open)+j:])
}

func contentSecurityPolicy(nonce string, origins []string) string {
	connect := "'self'"
	for _, origin := range origins {
		if origin == "" {
			continue
		}
		connect += " " + origin
	}
	return "default-src 'self'; script-src 'self'; style-src 'self' 'nonce-" + nonce +
		"'; img-src 'self' data: blob: http: https:; font-src 'self' data:; connect-src " + connect +
		"; frame-src 'none'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'"
}
