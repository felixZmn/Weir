package greader

import (
	"net/http"
)

// SubscriptionList returns greader subscription list JSON.
func (a *API) SubscriptionList(w http.ResponseWriter, r *http.Request) {
	p, ok := FromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	subs, err := a.Store.ListSubscriptionsByUser(r.Context(), p.UserID)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	folders, _ := a.Store.ListFoldersByUser(r.Context(), p.UserID)
	folderName := map[string]string{}
	for _, f := range folders {
		folderName[f.ID.String()] = f.Name
	}
	type cat struct {
		ID    string `json:"id"`
		Label string `json:"label"`
	}
	out := make([]map[string]any, 0, len(subs))
	for _, s := range subs {
		entry := map[string]any{
			"id":         FeedStreamID(s.URL),
			"title":      subscriptionDisplayTitle(s),
			"url":        s.URL,
			"htmlUrl":    subscriptionHTMLURL(s),
			"categories": []cat{},
		}
		if s.FolderID != nil {
			if name, ok := folderName[s.FolderID.String()]; ok {
				entry["categories"] = []cat{{ID: "user/-/label/" + name, Label: name}}
			}
		}
		out = append(out, entry)
	}
	writeJSON(w, http.StatusOK, map[string]any{"subscriptions": out})
}
