package greader

import (
	"net/http"
)

// TagList exposes folders as labels.
func (a *API) TagList(w http.ResponseWriter, r *http.Request) {
	p, ok := FromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	folders, err := a.Store.ListFoldersByUser(r.Context(), p.UserID)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	tags := make([]map[string]any, 0, len(folders)+2)
	tags = append(tags,
		map[string]any{"id": "user/-/state/com.google/starred", "type": "tag"},
		map[string]any{"id": "user/-/state/com.google/read", "type": "tag"},
	)
	for _, f := range folders {
		tags = append(tags, map[string]any{
			"id":    "user/-/label/" + f.Name,
			"type":  "folder",
			"label": f.Name,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"tags": tags})
}
