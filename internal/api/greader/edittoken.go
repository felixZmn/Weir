package greader

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/felix/weir/internal/api/logsafe"
)

// requireEditToken validates T for the current session; writes error response if invalid.
//
// FR-001a: state-changing operations MUST require a valid edit token from GET /token.
// Missing or invalid T is rejected. Auth/session tokens are not accepted as T.
func (a *API) requireEditToken(w http.ResponseWriter, r *http.Request) bool {
	p, ok := FromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return false
	}
	t := strings.TrimSpace(formOrQuery(r, "T"))
	path := logsafe.String(r.URL.Path)
	ua := logsafe.String(r.UserAgent())
	if t == "" {
		slog.Info("greader edit token missing",
			"path", path, "ua", ua)
		w.Header().Set("X-Reader-Google-Bad-Token", "true")
		http.Error(w, "Error=InvalidToken", http.StatusUnauthorized)
		return false
	}
	ok, err := a.Store.ValidateGreaderEditToken(r.Context(), p.UserID, p.SessionID, t)
	if err == nil && ok {
		return true
	}
	slog.Info("greader edit token rejected",
		"path", path, "ua", ua, "t_len", len(t))
	w.Header().Set("X-Reader-Google-Bad-Token", "true")
	http.Error(w, "Error=InvalidToken", http.StatusUnauthorized)
	return false
}
