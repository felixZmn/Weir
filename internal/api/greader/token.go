package greader

import (
	"log/slog"
	"net/http"
)

// Token issues a 57-char edit token.
func (a *API) Token(w http.ResponseWriter, r *http.Request) {
	p, ok := FromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	tok, err := a.Store.CreateGreaderEditToken(r.Context(), p.UserID, p.SessionID)
	if err != nil {
		slog.Error("greader token", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writePlain(w, http.StatusOK, tok)
}
