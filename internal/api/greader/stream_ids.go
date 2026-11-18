package greader

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/felix/weir/internal/store"
)

// StreamItemIDs returns item id lists for streams.
func (a *API) StreamItemIDs(w http.ResponseWriter, r *http.Request) {
	p, ok := FromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	n := 20
	if v := r.URL.Query().Get("n"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			n = parsed
		}
	}
	opts := store.ListArticlesOpts{Limit: n, Cursor: r.URL.Query().Get("c")}
	stream := r.URL.Query().Get("s")
	applyStreamFilters(&opts, stream, r.URL.Query().Get("xt"))

	if strings.HasPrefix(stream, "feed/") {
		subs, _ := a.Store.ListSubscriptionsByUser(r.Context(), p.UserID)
		sub := resolveSubscriptionFromStream(stream, subs)
		if sub == nil {
			writeJSON(w, http.StatusOK, map[string]any{"itemRefs": []map[string]any{}})
			return
		}
		opts.FeedName = sub.FeedName
	}

	arts, next, err := a.Store.ListArticlesForUser(r.Context(), p.UserID, opts)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	refs := make([]map[string]any, 0, len(arts))
	for _, art := range arts {
		// Decimal string — required by FeedMe / FreshRSS / Reeder itemRefs clients.
		refs = append(refs, map[string]any{"id": EncodeItemRefID(art.ID)})
	}
	resp := map[string]any{"itemRefs": refs}
	if next != "" {
		resp["continuation"] = next
	}
	writeJSON(w, http.StatusOK, resp)
}

func applyStreamFilters(opts *store.ListArticlesOpts, stream, xt string) {
	if strings.Contains(xt, "state/com.google/read") {
		opts.UnreadOnly = true
	}
	switch {
	case stream == "user/-/state/com.google/starred" || strings.HasSuffix(stream, "/state/com.google/starred"):
		opts.StarredOnly = true
	case stream == "user/-/state/com.google/reading-list" || strings.HasSuffix(stream, "/state/com.google/reading-list"):
		// default: all subscribed items
	}
}
