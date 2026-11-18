package greader

import (
	"net/http"
)

// UserInfo returns minimal user info for NNW/Reeder.
func (a *API) UserInfo(w http.ResponseWriter, r *http.Request) {
	p, ok := FromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	userName := ""
	if p.Email != nil {
		userName = *p.Email
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"userId":   p.UserID.String(),
		"userName": userName,
		"userEmail": userName,
	})
}
