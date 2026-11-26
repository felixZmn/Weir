package httpserver

import (
	"net/http"

	"github.com/felix/weir/internal/api/auth"
	"github.com/felix/weir/internal/api/feedbridge"
	"github.com/felix/weir/internal/api/greader"
	"github.com/felix/weir/internal/api/handlers"
	"github.com/felix/weir/internal/api/webui"
	"github.com/felix/weir/internal/store"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

// Deps wires the HTTP API.
type Deps struct {
	Store    *store.Store
	Verifier *auth.Verifier
	Bridge   *feedbridge.Bridge
	Issuer   string
	Audience string
	ClientID string
}

// NewRouter builds the chi router.
func NewRouter(d Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.Recoverer)
	r.Use(RequestLog)

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	r.Handle("/metrics", MetricsHandler())

	me := &handlers.Me{Store: d.Store}
	subs := &handlers.Subscriptions{Store: d.Store, Bridge: d.Bridge}
	folders := &handlers.Folders{Store: d.Store}
	opmlh := &handlers.OPML{Store: d.Store, Bridge: d.Bridge}
	articles := &handlers.Articles{Store: d.Store}
	syncCreds := &handlers.SyncCredentials{Store: d.Store}
	gr := &greader.API{Store: d.Store, Bridge: d.Bridge}
	gr.Mount(r)

	r.Method(http.MethodGet, "/v1/config", Metrics("/v1/config", &handlers.Config{
		Issuer:   d.Issuer,
		Audience: d.Audience,
		ClientID: d.ClientID,
	}))

	r.Group(func(pr chi.Router) {
		pr.Use(auth.Middleware(d.Verifier, d.Store))
		pr.Method(http.MethodGet, "/v1/me", Metrics("/v1/me", me))

		pr.Method(http.MethodGet, "/v1/subscriptions", Metrics("/v1/subscriptions", http.HandlerFunc(subs.List)))
		pr.Method(http.MethodPost, "/v1/subscriptions", Metrics("/v1/subscriptions", http.HandlerFunc(subs.Create)))
		pr.Method(http.MethodGet, "/v1/subscriptions/{id}", Metrics("/v1/subscriptions/{id}", http.HandlerFunc(subs.Get)))
		pr.Method(http.MethodPatch, "/v1/subscriptions/{id}", Metrics("/v1/subscriptions/{id}", http.HandlerFunc(subs.Patch)))
		pr.Method(http.MethodDelete, "/v1/subscriptions/{id}", Metrics("/v1/subscriptions/{id}", http.HandlerFunc(subs.Delete)))

		pr.Method(http.MethodGet, "/v1/folders", Metrics("/v1/folders", http.HandlerFunc(folders.List)))
		pr.Method(http.MethodPost, "/v1/folders", Metrics("/v1/folders", http.HandlerFunc(folders.Create)))
		pr.Method(http.MethodGet, "/v1/folders/{id}", Metrics("/v1/folders/{id}", http.HandlerFunc(folders.Get)))
		pr.Method(http.MethodPatch, "/v1/folders/{id}", Metrics("/v1/folders/{id}", http.HandlerFunc(folders.Patch)))
		pr.Method(http.MethodDelete, "/v1/folders/{id}", Metrics("/v1/folders/{id}", http.HandlerFunc(folders.Delete)))

		icons := &handlers.Icons{Store: d.Store}
		if d.Bridge != nil {
			icons.Namespace = d.Bridge.Namespace
		}
		pr.Method(http.MethodGet, "/v1/feeds/{feedName}/icon", Metrics("/v1/feeds/{feedName}/icon", http.HandlerFunc(icons.Get)))

		pr.Method(http.MethodGet, "/v1/articles", Metrics("/v1/articles", http.HandlerFunc(articles.List)))
		pr.Method(http.MethodGet, "/v1/articles/{id}", Metrics("/v1/articles/{id}", http.HandlerFunc(articles.Get)))
		pr.Method(http.MethodPatch, "/v1/articles/{id}/state", Metrics("/v1/articles/{id}/state", http.HandlerFunc(articles.PatchState)))

		pr.Method(http.MethodGet, "/v1/sync-credentials", Metrics("/v1/sync-credentials", http.HandlerFunc(syncCreds.List)))
		pr.Method(http.MethodPost, "/v1/sync-credentials", Metrics("/v1/sync-credentials", http.HandlerFunc(syncCreds.Create)))
		pr.Method(http.MethodDelete, "/v1/sync-credentials/{id}", Metrics("/v1/sync-credentials/{id}", http.HandlerFunc(syncCreds.Delete)))

		pr.Method(http.MethodGet, "/v1/opml", Metrics("/v1/opml", http.HandlerFunc(opmlh.Export)))
		pr.Method(http.MethodPost, "/v1/opml/preview", Metrics("/v1/opml/preview", http.HandlerFunc(opmlh.Preview)))
		pr.Method(http.MethodPost, "/v1/opml/import", Metrics("/v1/opml/import", http.HandlerFunc(opmlh.Import)))
	})

	var origins []string
	if d.Verifier != nil {
		origins = d.Verifier.ConnectOrigins()
	}
	mountWeb(r, webui.Assets(), origins)
	return r
}
