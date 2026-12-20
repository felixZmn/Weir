package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"unicode/utf8"

	weirv1a1 "github.com/felix/weir/api/v1alpha1"
	"github.com/felix/weir/internal/api/auth"
	"github.com/felix/weir/internal/api/feedbridge"
	"github.com/felix/weir/internal/opml"
	"github.com/felix/weir/internal/store"
	"github.com/felix/weir/internal/urlhash"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
)

const opmlFileLimit = 1_048_576
const opmlPlanLimit = 2_097_152

// OPML handles export, preview, and import.
type OPML struct {
	Store  *store.Store
	Bridge *feedbridge.Bridge
}

func (h *OPML) Export(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	folders, err := h.Store.ListFoldersByUser(r.Context(), p.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	subs, err := h.Store.ListSubscriptionsByUser(r.Context(), p.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	names := map[string]string{}
	folderNames := make([]string, 0, len(folders))
	for _, folder := range folders {
		names[folder.ID.String()] = folder.Name
		folderNames = append(folderNames, folder.Name)
	}
	feeds := make([]opml.Entry, 0, len(subs))
	for _, sub := range subs {
		entry := opml.Entry{URL: sub.URL}
		if sub.Title != nil {
			entry.Title = *sub.Title
		}
		if sub.Website != nil {
			entry.Website = *sub.Website
		}
		if sub.FolderID != nil {
			entry.Folder = names[sub.FolderID.String()]
		}
		feeds = append(feeds, entry)
	}
	body, err := opml.Render(folderNames, feeds)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.Header().Set("Content-Type", "text/x-opml; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="weir-subscriptions.opml"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

type planFeed struct {
	URL     string `json:"url"`
	Title   string `json:"title,omitempty"`
	Website string `json:"website,omitempty"`
	Folder  string `json:"folder,omitempty"`
}

type planBody struct {
	Folders []string   `json:"folders"`
	Feeds   []planFeed `json:"feeds"`
}

func (h *OPML) Preview(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	raw, tooBig, err := readLimited(w, r, opmlFileLimit)
	if tooBig {
		writeError(w, http.StatusBadRequest, "file is larger than 1 MB")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "file is not an OPML subscription list")
		return
	}
	doc, err := opml.Parse(raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	subs, err := h.Store.ListSubscriptionsByUser(r.Context(), p.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	followed := map[string]bool{}
	for _, sub := range subs {
		followed[sub.NormalizedURL] = true
	}
	folders, err := h.Store.ListFoldersByUser(r.Context(), p.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	have := map[string]bool{}
	for _, folder := range folders {
		have[folder.Name] = true
	}
	plan := planBody{Folders: []string{}, Feeds: []planFeed{}}
	already := 0
	for _, feed := range doc.Feeds {
		norm, err := urlhash.Normalize(feed.URL)
		if err != nil {
			continue
		}
		if followed[norm] {
			already++
			continue
		}
		plan.Feeds = append(plan.Feeds, planFeed{
			URL:     feed.URL,
			Title:   feed.Title,
			Website: feed.Website,
			Folder:  feed.Folder,
		})
	}
	seen := map[string]bool{}
	for _, name := range doc.Folders {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] || have[name] {
			continue
		}
		seen[name] = true
		plan.Folders = append(plan.Folders, name)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"feedsToAdd":           len(plan.Feeds),
		"feedsAlreadyFollowed": already,
		"foldersToCreate":      len(plan.Folders),
		"outlinesSkipped":      doc.Skipped,
		"plan":                 plan,
	})
}

func (h *OPML) Import(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	raw, tooBig, err := readLimited(w, r, opmlPlanLimit)
	if tooBig {
		writeError(w, http.StatusBadRequest, "import is too large")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	var plan planBody
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&plan); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if len(plan.Feeds) > 2000 {
		writeError(w, http.StatusBadRequest, "file has more than 2000 feeds")
		return
	}
	if len(plan.Folders) == 0 && len(plan.Feeds) == 0 {
		writeJSON(w, http.StatusOK, map[string]int{"feedsAdded": 0, "foldersCreated": 0})
		return
	}
	seenURL := map[string]bool{}
	imports := make([]store.ImportFeed, 0, len(plan.Feeds))
	for _, name := range plan.Folders {
		name = strings.TrimSpace(name)
		if utf8.RuneCountInString(name) > 200 {
			writeError(w, http.StatusBadRequest, "name is too long")
			return
		}
	}
	for _, feed := range plan.Feeds {
		if utf8.RuneCountInString(strings.TrimSpace(feed.Title)) > 200 {
			writeError(w, http.StatusBadRequest, "title is too long")
			return
		}
		if utf8.RuneCountInString(strings.TrimSpace(feed.Folder)) > 200 {
			writeError(w, http.StatusBadRequest, "name is too long")
			return
		}
		normalized, feedName, err := urlhash.NameFromURL(feed.URL)
		if err != nil || seenURL[normalized] {
			writeError(w, http.StatusBadRequest, "invalid url")
			return
		}
		seenURL[normalized] = true
		website := strings.TrimSpace(feed.Website)
		if website != "" {
			if _, err := urlhash.Normalize(website); err != nil {
				writeError(w, http.StatusBadRequest, "invalid website")
				return
			}
		}
		item := store.ImportFeed{
			URL:           strings.TrimSpace(feed.URL),
			NormalizedURL: normalized,
			FeedName:      feedName,
		}
		if title := strings.TrimSpace(feed.Title); title != "" {
			item.Title = &title
		}
		if website != "" {
			item.Website = &website
		}
		item.Folder = strings.TrimSpace(feed.Folder)
		imports = append(imports, item)
	}

	made, err := h.ensureImportFeeds(r.Context(), imports)
	// Compensation must outlive a canceled request so a gateway timeout
	// does not leave Feed objects this attempt created.
	cleanupCtx := context.WithoutCancel(r.Context())
	release := func() {
		for _, item := range made {
			if item.created {
				releaseFeed(cleanupCtx, h.Store, h.Bridge, item.normalized, item.name)
			}
		}
	}
	if err != nil {
		slog.Error("feed ensure failed", "err", err)
		release()
		if h.Bridge == nil || h.Bridge.Client == nil {
			writeError(w, http.StatusServiceUnavailable, "feed control plane unavailable")
			return
		}
		writeError(w, http.StatusInternalServerError, "feed ensure failed")
		return
	}
	foldersCreated, feedsAdded, err := h.Store.ImportLibrary(r.Context(), p.UserID, plan.Folders, imports)
	if err != nil {
		release()
		if err.Error() == "import did not complete" {
			writeError(w, http.StatusConflict, "import did not complete")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{
		"feedsAdded":     feedsAdded,
		"foldersCreated": foldersCreated,
	})
}

type ensuredFeed struct {
	normalized string
	name       string
	created    bool
}

func (h *OPML) ensureImportFeeds(ctx context.Context, imports []store.ImportFeed) ([]ensuredFeed, error) {
	if len(imports) == 0 {
		return nil, nil
	}
	if h.Bridge == nil || h.Bridge.Client == nil {
		return nil, errors.New("feed control plane unavailable")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make([]ensuredFeed, len(imports))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 20)
	var once sync.Once
	var ensureErr error
	fail := func(err error) {
		once.Do(func() {
			ensureErr = err
			cancel()
		})
	}
	for i := range imports {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-sem }()
			feed := imports[i]
			var current weirv1a1.Feed
			getErr := h.Bridge.Client.Get(ctx, types.NamespacedName{Namespace: h.Bridge.Namespace, Name: feed.FeedName}, &current)
			created := apierrors.IsNotFound(getErr)
			if getErr != nil && !created {
				results[i] = ensuredFeed{normalized: feed.NormalizedURL, name: feed.FeedName}
				fail(getErr)
				return
			}
			if _, _, err := h.Bridge.EnsureFeed(ctx, feed.URL); err != nil {
				results[i] = ensuredFeed{normalized: feed.NormalizedURL, name: feed.FeedName, created: created}
				fail(err)
				return
			}
			results[i] = ensuredFeed{normalized: feed.NormalizedURL, name: feed.FeedName, created: created}
		}(i)
	}
	wg.Wait()
	return results, ensureErr
}

func readLimited(w http.ResponseWriter, r *http.Request, limit int64) ([]byte, bool, error) {
	if r.ContentLength > limit {
		return nil, true, errors.New("too big")
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	defer func() { _ = r.Body.Close() }()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var max *http.MaxBytesError
		if errors.As(err, &max) {
			return nil, true, err
		}
		return nil, false, err
	}
	return body, false, nil
}
