package greader

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/felix/weir/internal/store"
	"github.com/go-chi/chi/v5"
)

// StreamContents serves reading-list / starred / feed streams.
func (a *API) StreamContents(w http.ResponseWriter, r *http.Request) {
	p, ok := FromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	streamID := streamIDFromRequest(r)
	n := 20
	if v := r.URL.Query().Get("n"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			n = parsed
		}
	}
	opts := store.ListArticlesOpts{Limit: n, Cursor: r.URL.Query().Get("c")}
	applyStreamFilters(&opts, streamID, r.URL.Query().Get("xt"))

	subs, _ := a.Store.ListSubscriptionsByUser(r.Context(), p.UserID)
	title := streamTitle(streamID)
	if sub := resolveSubscriptionFromStream(streamID, subs); sub != nil {
		opts.FeedName = sub.FeedName
		streamID = FeedStreamID(sub.URL)
		title = subscriptionDisplayTitle(*sub)
	} else if u, ok := ParseFeedStreamID(streamID); ok {
		// URL-form stream for a feed the user is not subscribed to → empty.
		streamID = FeedStreamID(u)
		writeJSON(w, http.StatusOK, map[string]any{
			"id": streamID, "title": displayFeedTitle(u), "updated": time.Now().Unix(),
			"items": []map[string]any{},
		})
		return
	} else if _, ok := ParseNumericFeedStream(streamID); ok {
		writeJSON(w, http.StatusOK, map[string]any{
			"id": streamID, "title": title, "updated": time.Now().Unix(),
			"items": []map[string]any{},
		})
		return
	} else if streamID == "" || strings.HasSuffix(streamID, "/state/com.google/reading-list") {
		streamID = "user/-/state/com.google/reading-list"
		title = "Reading list"
	}

	arts, next, err := a.Store.ListArticlesForUser(r.Context(), p.UserID, opts)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	origins := a.originIndex(r, p.UserID)
	items := make([]map[string]any, 0, len(arts))
	for _, art := range arts {
		// Always attribute items to their feed stream — FeedMe uses origin.streamId
		// to place articles; reading-list here creates an untitled ghost feed.
		items = append(items, articleToGreader(art, origins.originFor(art)))
	}
	resp := map[string]any{
		"id":      streamID,
		"title":   title,
		"updated": time.Now().Unix(),
		"items":   items,
	}
	if next != "" {
		resp["continuation"] = next
	}
	writeJSON(w, http.StatusOK, resp)
}

func streamTitle(streamID string) string {
	switch {
	case streamID == "user/-/state/com.google/starred" || strings.HasSuffix(streamID, "/state/com.google/starred"):
		return "Starred"
	case streamID == "user/-/state/com.google/reading-list" || strings.HasSuffix(streamID, "/state/com.google/reading-list"):
		return "Reading list"
	default:
		return ""
	}
}

// streamIDFromRequest recovers the stream id from ?s= or the contents path.
// Path-based feed/https://… often arrives as feed/https:/… after // collapse.
func streamIDFromRequest(r *http.Request) string {
	if s := r.URL.Query().Get("s"); s != "" {
		return s
	}
	const marker = "/stream/contents/"
	uri := r.URL.RequestURI()
	if i := strings.Index(uri, marker); i >= 0 {
		rest := uri[i+len(marker):]
		if q := strings.IndexAny(rest, "?#"); q >= 0 {
			rest = rest[:q]
		}
		if unesc, err := url.PathUnescape(rest); err == nil {
			rest = unesc
		}
		return strings.TrimPrefix(rest, "/")
	}
	return strings.TrimPrefix(chi.URLParam(r, "*"), "/")
}

func articleToGreader(a store.Article, origin itemOrigin) map[string]any {
	title := ""
	if a.Title != nil {
		title = *a.Title
	}
	href := ""
	if a.Link != nil {
		href = *a.Link
	}
	content := ""
	if a.ContentHTML != nil {
		content = *a.ContentHTML
	}
	published := int64(0)
	if a.PublishedAt != nil {
		published = a.PublishedAt.Unix()
	}
	categories := []string{"user/-/state/com.google/reading-list"}
	if a.Read {
		categories = append(categories, "user/-/state/com.google/read")
	}
	if a.Starred {
		categories = append(categories, "user/-/state/com.google/starred")
	}
	if origin.StreamID != "" && strings.HasPrefix(origin.StreamID, "feed/") {
		categories = append(categories, origin.StreamID)
	}
	originObj := map[string]string{"streamId": origin.StreamID}
	if origin.Title != "" {
		originObj["title"] = origin.Title
	}
	if origin.HTMLURL != "" {
		originObj["htmlUrl"] = origin.HTMLURL
	}
	return map[string]any{
		"id":            EncodeItemID(a.ID),
		"title":         title,
		"published":     published,
		"updated":       published,
		"canonical":     []map[string]string{{"href": href}},
		"alternate":     []map[string]string{{"href": href, "type": "text/html"}},
		"categories":    categories,
		"origin":        originObj,
		"summary":       map[string]string{"content": content},
		"content":       map[string]string{"content": content},
		"crawlTimeMsec": strconv.FormatInt(published*1000, 10),
	}
}
