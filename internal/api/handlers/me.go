package handlers

import (
	"net/http"

	"github.com/felix/weir/internal/api/auth"
	"github.com/felix/weir/internal/store"
)

// Me handles GET /v1/me.
type Me struct {
	Store *store.Store
}

func (h *Me) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	subCount, err := h.Store.CountSubscriptionsByUser(r.Context(), p.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	folderCount, err := h.Store.CountFoldersByUser(r.Context(), p.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	user := map[string]any{
		"id":  p.UserID.String(),
		"sub": p.Subject,
	}
	if p.Email != nil {
		user["email"] = *p.Email
	} else {
		user["email"] = nil
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user":               user,
		"subscriptionCount":  subCount,
		"folderCount":        folderCount,
	})
}
