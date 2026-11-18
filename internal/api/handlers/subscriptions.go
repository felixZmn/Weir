package handlers

import (
	"log/slog"
	"net/http"
	"net/url"

	"github.com/felix/weir/internal/api/auth"
	"github.com/felix/weir/internal/api/feedbridge"
	"github.com/felix/weir/internal/store"
	"github.com/felix/weir/internal/urlhash"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// Subscriptions handles subscription routes.
type Subscriptions struct {
	Store  *store.Store
	Bridge *feedbridge.Bridge
}

func (h *Subscriptions) List(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	subs, err := h.Store.ListSubscriptionsByUser(r.Context(), p.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	items := make([]any, 0, len(subs))
	for _, s := range subs {
		items = append(items, subJSON(s))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Subscriptions) Create(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var body struct {
		URL      string  `json:"url"`
		FolderID *string `json:"folderId"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if err := validateFeedURL(body.URL); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var folderID *uuid.UUID
	if body.FolderID != nil && *body.FolderID != "" {
		id, err := uuid.Parse(*body.FolderID)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid folderId")
			return
		}
		f, err := h.Store.GetFolderByIDForUser(r.Context(), p.UserID, id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if f == nil {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		folderID = &id
	}
	normalized, feedName, err := urlhash.NameFromURL(body.URL)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid url")
		return
	}
	sub, created, err := h.Store.CreateSubscription(r.Context(), p.UserID, body.URL, normalized, feedName, folderID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if h.Bridge == nil {
		slog.Error("feed ensure skipped: bridge not configured")
		writeError(w, http.StatusServiceUnavailable, "feed control plane unavailable")
		return
	}
	if _, _, err := h.Bridge.EnsureFeed(r.Context(), body.URL); err != nil {
		slog.Error("feed ensure failed", "err", err, "url", body.URL)
		writeError(w, http.StatusInternalServerError, "feed ensure failed")
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, subJSON(*sub))
}

func (h *Subscriptions) Get(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "not found")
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
	writeJSON(w, http.StatusOK, subJSON(*sub))
}

func (h *Subscriptions) Patch(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	var body struct {
		FolderID *string `json:"folderId"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	var folderID *uuid.UUID
	if body.FolderID != nil {
		if *body.FolderID == "" {
			folderID = nil
		} else {
			fid, err := uuid.Parse(*body.FolderID)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid folderId")
				return
			}
			f, err := h.Store.GetFolderByIDForUser(r.Context(), p.UserID, fid)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "internal error")
				return
			}
			if f == nil {
				writeError(w, http.StatusNotFound, "not found")
				return
			}
			folderID = &fid
		}
	}
	sub, err := h.Store.SetSubscriptionFolder(r.Context(), p.UserID, id, folderID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if sub == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	writeJSON(w, http.StatusOK, subJSON(*sub))
}

func (h *Subscriptions) Delete(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	normalized, deleted, err := h.Store.DeleteSubscriptionByIDForUser(r.Context(), p.UserID, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	n, err := h.Store.CountSubscriptionsByNormalizedURL(r.Context(), normalized)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if n == 0 {
		if h.Bridge == nil {
			slog.Error("feed GC skipped: bridge not configured", "normalized_url", normalized)
			writeError(w, http.StatusServiceUnavailable, "feed control plane unavailable")
			return
		}
		crCount, err := feedbridge.CountCRSubscriptions(r.Context(), h.Bridge.Client, h.Bridge.Namespace, normalized)
		if err != nil {
			slog.Error("feed GC: count CR subscriptions failed", "err", err, "normalized_url", normalized)
			writeError(w, http.StatusInternalServerError, "feed gc failed")
			return
		}
		if crCount == 0 {
			feedName := urlhash.Name(normalized)
			if err := h.Bridge.DeleteFeed(r.Context(), feedName); err != nil {
				slog.Error("feed delete failed", "err", err, "feed", feedName)
				writeError(w, http.StatusInternalServerError, "feed delete failed")
				return
			}
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func subJSON(s store.Subscription) map[string]any {
	m := map[string]any{
		"id":            s.ID.String(),
		"url":           s.URL,
		"normalizedUrl": s.NormalizedURL,
		"feedName":      s.FeedName,
		"createdAt":     s.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
	}
	if s.FolderID != nil {
		m["folderId"] = s.FolderID.String()
	} else {
		m["folderId"] = nil
	}
	if s.Title != nil {
		m["title"] = *s.Title
	}
	if s.Website != nil {
		m["website"] = *s.Website
	}
	return m
}

func validateFeedURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return errInvalidURL
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errInvalidURL
	}
	return nil
}

type urlError string

func (e urlError) Error() string { return string(e) }

const errInvalidURL = urlError("invalid feed url")
