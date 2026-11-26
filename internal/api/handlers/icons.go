package handlers

import (
	"net/http"
	"strings"

	"github.com/felix/weir/internal/api/auth"
	"github.com/felix/weir/internal/store"
	"github.com/go-chi/chi/v5"
)

// Icons serves the stored picture for a feed the caller follows.
type Icons struct {
	Store     *store.Store
	Namespace string
}

func (h *Icons) Get(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if h.Store == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	feedName := chi.URLParam(r, "feedName")
	follows, err := h.Store.UserFollowsFeed(r.Context(), p.UserID, feedName)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !follows {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	row, err := h.Store.GetFeedIcon(r.Context(), h.Namespace+"/"+feedName)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if row == nil || len(row.Content) == 0 || row.ContentSHA256 == "" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	etag := `"` + row.ContentSHA256 + `"`
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "private, max-age=86400")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	if etagMatch(r.Header.Get("If-None-Match"), row.ContentSHA256) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", row.MediaType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(row.Content)
}

func etagMatch(header, hash string) bool {
	header = strings.TrimSpace(header)
	header = strings.TrimPrefix(header, "W/")
	header = strings.Trim(header, `"`)
	return header != "" && header == hash
}
