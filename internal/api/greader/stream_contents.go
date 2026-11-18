package greader

import (
	"net/http"
)

// StreamItemContents returns item bodies by id.
func (a *API) StreamItemContents(w http.ResponseWriter, r *http.Request) {
	p, ok := FromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	_ = r.ParseForm()
	ids := r.Form["i"]
	if len(ids) == 0 {
		ids = r.URL.Query()["i"]
	}
	originByFeed := a.originIndex(r, p.UserID)
	items := make([]map[string]any, 0, len(ids))
	for _, raw := range ids {
		itemID, err := DecodeItemID(raw)
		if err != nil {
			continue
		}
		art, err := a.Store.GetArticleForUser(r.Context(), p.UserID, itemID)
		if err != nil || art == nil {
			continue
		}
		items = append(items, articleToGreader(*art, originByFeed.originFor(*art)))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
