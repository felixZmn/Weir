package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	weirv1a1 "github.com/felix/weir/api/v1alpha1"
	"github.com/felix/weir/internal/api/auth"
	"github.com/felix/weir/internal/api/feedbridge"
	"github.com/felix/weir/internal/store"
	"github.com/felix/weir/internal/urlhash"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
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
	subs, err = h.attachIcons(r.Context(), subs)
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
	if err := h.attachIcon(r.Context(), sub); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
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
	if err := h.attachIcon(r.Context(), sub); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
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
	var body subscriptionPatch
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	existing, err := h.Store.GetSubscriptionByIDForUser(r.Context(), p.UserID, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if existing == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	patch := store.SubscriptionPatch{}
	if body.titleSet {
		patch.TitleSet = true
		if body.title != nil {
			patch.Title = strings.TrimSpace(*body.title)
		}
		if utf8.RuneCountInString(patch.Title) > 200 {
			writeError(w, http.StatusBadRequest, "title is too long")
			return
		}
	}
	if body.websiteSet {
		patch.WebsiteSet = true
		if body.website != nil {
			patch.Website = strings.TrimSpace(*body.website)
		}
		if patch.Website != "" {
			if _, err := urlhash.Normalize(patch.Website); err != nil {
				writeError(w, http.StatusBadRequest, "invalid website")
				return
			}
		}
	}
	if body.urlSet {
		raw := strings.TrimSpace(body.url)
		normalized, feedName, err := urlhash.NameFromURL(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid url")
			return
		}
		patch.URLSet = true
		patch.URL = raw
		patch.NormalizedURL = normalized
		patch.FeedName = feedName
	}
	if body.folderSet {
		patch.FolderSet = true
		if body.folderID != nil && strings.TrimSpace(*body.folderID) != "" {
			fid, err := uuid.Parse(strings.TrimSpace(*body.folderID))
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid folderId")
				return
			}
			folder, err := h.Store.GetFolderByIDForUser(r.Context(), p.UserID, fid)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "internal error")
				return
			}
			if folder == nil {
				writeError(w, http.StatusNotFound, "not found")
				return
			}
			patch.FolderID = &fid
		}
	}

	changedURL := patch.URLSet && patch.NormalizedURL != existing.NormalizedURL
	createdFeed := false
	if changedURL {
		if h.Bridge == nil || h.Bridge.Client == nil {
			slog.Error("feed ensure skipped: bridge not configured")
			writeError(w, http.StatusServiceUnavailable, "feed control plane unavailable")
			return
		}
		var current weirv1a1.Feed
		getErr := h.Bridge.Client.Get(r.Context(), types.NamespacedName{Namespace: h.Bridge.Namespace, Name: patch.FeedName}, &current)
		if apierrors.IsNotFound(getErr) {
			createdFeed = true
		} else if getErr != nil {
			slog.Error("feed ensure failed", "err", getErr)
			writeError(w, http.StatusInternalServerError, "feed ensure failed")
			return
		}
		if _, _, err := h.Bridge.EnsureFeed(r.Context(), patch.URL); err != nil {
			slog.Error("feed ensure failed", "err", err)
			if createdFeed {
				releaseFeed(r.Context(), h.Store, h.Bridge, patch.NormalizedURL, patch.FeedName)
			}
			writeError(w, http.StatusInternalServerError, "feed ensure failed")
			return
		}
	}

	sub, err := h.Store.UpdateSubscription(r.Context(), p.UserID, id, patch)
	if err != nil {
		if createdFeed {
			releaseFeed(r.Context(), h.Store, h.Bridge, patch.NormalizedURL, patch.FeedName)
		}
		if err.Error() == "already followed" {
			writeError(w, http.StatusConflict, "already followed")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if sub == nil {
		if createdFeed {
			releaseFeed(r.Context(), h.Store, h.Bridge, patch.NormalizedURL, patch.FeedName)
		}
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if changedURL {
		releaseFeed(r.Context(), h.Store, h.Bridge, existing.NormalizedURL, existing.FeedName)
	}
	if err := h.attachIcon(r.Context(), sub); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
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
	if s.IconHash != "" {
		m["iconHash"] = s.IconHash
	}
	return m
}

func (h *Subscriptions) attachIcons(ctx context.Context, subs []store.Subscription) ([]store.Subscription, error) {
	if h.Bridge == nil || h.Store == nil || len(subs) == 0 {
		return subs, nil
	}
	ids := make([]string, len(subs))
	for i, s := range subs {
		ids[i] = h.Bridge.Namespace + "/" + s.FeedName
	}
	hashes, err := h.Store.IconHashes(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range subs {
		subs[i].IconHash = hashes[h.Bridge.Namespace+"/"+subs[i].FeedName]
	}
	return subs, nil
}

func (h *Subscriptions) attachIcon(ctx context.Context, s *store.Subscription) error {
	if s == nil || h.Bridge == nil || h.Store == nil {
		return nil
	}
	hash, err := h.Store.IconHash(ctx, h.Bridge.Namespace+"/"+s.FeedName)
	if err != nil {
		return err
	}
	s.IconHash = hash
	return nil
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

type subscriptionPatch struct {
	titleSet   bool
	title      *string
	urlSet     bool
	url        string
	websiteSet bool
	website    *string
	folderSet  bool
	folderID   *string
}

func (p *subscriptionPatch) UnmarshalJSON(b []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	for key := range raw {
		switch key {
		case "title", "url", "website", "folderId":
		default:
			return errors.New("unknown field")
		}
	}
	if v, ok := raw["title"]; ok {
		p.titleSet = true
		if string(v) != "null" {
			var s string
			if err := json.Unmarshal(v, &s); err != nil {
				return err
			}
			p.title = &s
		}
	}
	if v, ok := raw["website"]; ok {
		p.websiteSet = true
		if string(v) != "null" {
			var s string
			if err := json.Unmarshal(v, &s); err != nil {
				return err
			}
			p.website = &s
		}
	}
	if v, ok := raw["url"]; ok {
		if string(v) == "null" {
			return errors.New("invalid url")
		}
		var s string
		if err := json.Unmarshal(v, &s); err != nil {
			return err
		}
		p.urlSet = true
		p.url = s
	}
	if v, ok := raw["folderId"]; ok {
		p.folderSet = true
		if string(v) != "null" {
			var s string
			if err := json.Unmarshal(v, &s); err != nil {
				return err
			}
			p.folderID = &s
		}
	}
	return nil
}

func releaseFeed(ctx context.Context, st *store.Store, bridge *feedbridge.Bridge, normalized, name string) {
	if bridge == nil || bridge.Client == nil || name == "" {
		return
	}
	n, err := st.CountSubscriptionsByNormalizedURL(ctx, normalized)
	if err != nil || n > 0 {
		return
	}
	cr, err := feedbridge.CountCRSubscriptions(ctx, bridge.Client, bridge.Namespace, normalized)
	if err != nil || cr > 0 {
		return
	}
	if err := bridge.DeleteFeed(ctx, name); err != nil {
		slog.Error("feed delete failed", "err", err, "feed", name)
	}
}
