package greader

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/felix/weir/internal/store"
	"github.com/google/uuid"
)

type itemOrigin struct {
	StreamID string
	Title    string
	HTMLURL  string
}

type originIndex map[string]itemOrigin // feed_name / suffix / url / stream id → origin

func (a *API) originIndex(r *http.Request, userID uuid.UUID) originIndex {
	return a.originIndexCtx(r.Context(), userID)
}

func (a *API) originIndexCtx(ctx context.Context, userID uuid.UUID) originIndex {
	subs, err := a.Store.ListSubscriptionsByUser(ctx, userID)
	if err != nil {
		return originIndex{}
	}
	out := make(originIndex, len(subs)*4)
	for _, s := range subs {
		o := itemOrigin{
			StreamID: FeedStreamID(s.URL),
			Title:    subscriptionDisplayTitle(s),
			HTMLURL:  subscriptionHTMLURL(s),
		}
		out[s.FeedName] = o
		out[s.NormalizedURL] = o
		out[s.URL] = o
		out[o.StreamID] = o
		out[strconv.FormatInt(FeedNumericID(s.URL), 10)] = o
	}
	return out
}

func (idx originIndex) originFor(art store.Article) itemOrigin {
	if o, ok := idx[art.FeedID]; ok {
		return o
	}
	for name, o := range idx {
		if name != "" && (art.FeedID == name || strings.HasSuffix(art.FeedID, "/"+name)) {
			return o
		}
	}
	// Fallback: still attribute to reading-list only if we cannot map the feed.
	return itemOrigin{StreamID: "user/-/state/com.google/reading-list", Title: "Reading list"}
}

func subscriptionDisplayTitle(s store.Subscription) string {
	if s.Title != nil && strings.TrimSpace(*s.Title) != "" {
		return strings.TrimSpace(*s.Title)
	}
	return displayFeedTitle(s.URL)
}

func subscriptionHTMLURL(s store.Subscription) string {
	if s.Website != nil && strings.TrimSpace(*s.Website) != "" {
		return strings.TrimSpace(*s.Website)
	}
	return s.URL
}

func displayFeedTitle(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return raw
	}
	host := u.Hostname()
	if host == "" {
		return raw
	}
	return host
}

func subForURL(subs []store.Subscription, raw string) *store.Subscription {
	for i := range subs {
		s := &subs[i]
		if s.URL == raw || s.NormalizedURL == raw {
			return s
		}
		if FeedNumericID(s.URL) == FeedNumericID(raw) {
			return s
		}
	}
	return nil
}

// resolveFeedURLFromStream maps feed/<url> or feed/<numeric> to a subscription URL.
func resolveFeedURLFromStream(stream string, subs []store.Subscription) (string, bool) {
	if u, ok := ParseFeedStreamID(stream); ok {
		if sub := subForURL(subs, u); sub != nil {
			return sub.URL, true
		}
		return u, true
	}
	id, ok := ParseNumericFeedStream(stream)
	if !ok {
		return "", false
	}
	for _, s := range subs {
		if FeedNumericID(s.URL) == id || FeedNumericID(s.NormalizedURL) == id {
			return s.URL, true
		}
	}
	return "", false
}

func resolveSubscriptionFromStream(stream string, subs []store.Subscription) *store.Subscription {
	u, ok := resolveFeedURLFromStream(stream, subs)
	if !ok {
		return nil
	}
	return subForURL(subs, u)
}
