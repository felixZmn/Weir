package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/felix/weir/internal/api/auth"
	"github.com/felix/weir/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// Articles handles article routes.
type Articles struct {
	Store *store.Store
}

func (h *Articles) List(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	opts := store.ListArticlesOpts{
		UnreadOnly:  r.URL.Query().Get("unread") == "true",
		StarredOnly: r.URL.Query().Get("starred") == "true",
		Cursor:      r.URL.Query().Get("cursor"),
	}
	subRaw := r.URL.Query().Get("subscriptionId")
	folderRaw := r.URL.Query().Get("folderId")
	if subRaw != "" && folderRaw != "" {
		writeError(w, http.StatusBadRequest, "invalid filter")
		return
	}
	if subRaw != "" {
		id, err := uuid.Parse(subRaw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid filter")
			return
		}
		sub, err := h.Store.GetSubscriptionByIDForUser(r.Context(), p.UserID, id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if sub == nil {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		opts.SubscriptionID = &id
	}
	if folderRaw != "" {
		id, err := uuid.Parse(folderRaw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid filter")
			return
		}
		folder, err := h.Store.GetFolderByIDForUser(r.Context(), p.UserID, id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if folder == nil {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		opts.FolderID = &id
	}
	if lim := r.URL.Query().Get("limit"); lim != "" {
		n, err := strconv.Atoi(lim)
		if err != nil || n < 1 {
			writeError(w, http.StatusBadRequest, "invalid limit")
			return
		}
		opts.Limit = n
	}
	if q := strings.TrimSpace(r.URL.Query().Get("q")); q != "" {
		if utf8.RuneCountInString(q) > 200 {
			writeError(w, http.StatusBadRequest, "invalid q")
			return
		}
		opts.Query = q
	}
	items, next, err := h.Store.ListArticlesForUser(r.Context(), p.UserID, opts)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	out := make([]any, 0, len(items))
	for _, a := range items {
		out = append(out, articleJSON(a))
	}
	resp := map[string]any{"items": out}
	if next != "" {
		resp["nextCursor"] = next
	} else {
		resp["nextCursor"] = nil
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Articles) Get(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	a, err := h.Store.GetArticleForUser(r.Context(), p.UserID, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if a == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	writeJSON(w, http.StatusOK, articleJSON(*a))
}

func (h *Articles) PatchState(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	a, err := h.Store.GetArticleForUser(r.Context(), p.UserID, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if a == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	var body struct {
		Read    *bool `json:"read"`
		Starred *bool `json:"starred"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if body.Read == nil && body.Starred == nil {
		writeError(w, http.StatusBadRequest, "read or starred required")
		return
	}
	st, err := h.Store.UpsertArticleState(r.Context(), p.UserID, id, body.Read, body.Starred)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"itemId":  strconv.FormatInt(st.ItemID, 10),
		"read":    st.Read,
		"starred": st.Starred,
	})
}

func articleJSON(a store.Article) map[string]any {
	m := map[string]any{
		"id":          strconv.FormatInt(a.ID, 10),
		"feedId":      a.FeedID,
		"read":        a.Read,
		"starred":     a.Starred,
		"title":       a.Title,
		"link":        a.Link,
		"contentHtml": a.ContentHTML,
	}
	if a.PublishedAt != nil {
		m["publishedAt"] = a.PublishedAt.UTC().Format("2006-01-02T15:04:05Z07:00")
	} else {
		m["publishedAt"] = nil
	}
	if a.IconHash != nil && *a.IconHash != "" {
		m["iconHash"] = *a.IconHash
	}
	return m
}
