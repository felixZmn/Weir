package greader

import (
	"log/slog"
	"net/http"
)

// QuickAdd subscribes by URL.
func (a *API) QuickAdd(w http.ResponseWriter, r *http.Request) {
	if !a.requireEditToken(w, r) {
		return
	}
	p, ok := FromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	raw := formOrQuery(r, "quickadd")
	if raw == "" {
		raw = formOrQuery(r, "q")
	}
	if err := a.doSubscribe(r, p.UserID, raw, "", ""); err != nil {
		slog.Error("greader quickadd", "err", err)
		http.Error(w, "Error=Unknown", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"numResults": 1,
		"streamId":   FeedStreamID(raw),
	})
}
