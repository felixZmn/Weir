package greader

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/felix/weir/internal/api/feedbridge"
	"github.com/felix/weir/internal/store"
	"github.com/go-chi/chi/v5"
)

// API holds greader protocol handlers.
type API struct {
	Store  *store.Store
	Bridge *feedbridge.Bridge
}

// Mount registers greader routes on r (root paths).
// Also mounts under /api/greader.php for FreshRSS-oriented clients (e.g. FeedMe).
func (a *API) Mount(r chi.Router) {
	a.mountRoutes(r)
	r.Route("/api/greader.php", func(sr chi.Router) {
		a.mountRoutes(sr)
	})
}

func (a *API) mountRoutes(r chi.Router) {
	r.MethodFunc(http.MethodPost, "/accounts/ClientLogin", a.ClientLogin)
	r.MethodFunc(http.MethodGet, "/accounts/ClientLogin", a.ClientLogin)

	r.Group(func(gr chi.Router) {
		gr.Use(AuthMiddleware(a.Store))
		gr.Get("/reader/api/0/token", a.Token)
		gr.Get("/reader/api/0/user-info", a.UserInfo)
		gr.Get("/reader/api/0/subscription/list", a.SubscriptionList)
		gr.Get("/reader/api/0/unread-count", a.UnreadCount)
		gr.Get("/reader/api/0/tag/list", a.TagList)
		// Bare /stream/contents?s=… (BazQux/FeedMe) and path /stream/contents/…
		gr.Get("/reader/api/0/stream/contents", wrapCounted(streamFetchTotal, a.StreamContents))
		gr.Get("/reader/api/0/stream/contents/*", wrapCounted(streamFetchTotal, a.StreamContents))
		gr.Get("/reader/api/0/stream/items/ids", a.StreamItemIDs)
		gr.MethodFunc(http.MethodGet, "/reader/api/0/stream/items/contents", a.StreamItemContents)
		gr.MethodFunc(http.MethodPost, "/reader/api/0/stream/items/contents", a.StreamItemContents)
		gr.Post("/reader/api/0/edit-tag", wrapCounted(editTagTotal, a.EditTag))
		gr.MethodFunc(http.MethodGet, "/reader/api/0/subscription/edit", a.SubscriptionEdit)
		gr.MethodFunc(http.MethodPost, "/reader/api/0/subscription/edit", a.SubscriptionEdit)
		gr.Post("/reader/api/0/subscription/quickadd", a.QuickAdd)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writePlain(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

func formOrQuery(r *http.Request, key string) string {
	if err := r.ParseForm(); err == nil {
		if v := r.Form.Get(key); v != "" {
			return v
		}
	}
	return r.URL.Query().Get(key)
}

func wantJSON(r *http.Request) bool {
	return strings.EqualFold(formOrQuery(r, "output"), "json")
}
