package greader

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"
)

// ClientLogin implements /accounts/ClientLogin.
func (a *API) ClientLogin(w http.ResponseWriter, r *http.Request) {
	email := strings.TrimSpace(formOrQuery(r, "Email"))
	if email == "" {
		email = strings.TrimSpace(formOrQuery(r, "email"))
	}
	passwd := formOrQuery(r, "Passwd")
	if passwd == "" {
		passwd = formOrQuery(r, "passwd")
	}
	if email == "" || passwd == "" {
		slog.Info("greader ClientLogin missing fields")
		observeClientLogin(false)
		http.Error(w, "Error=BadAuthentication", http.StatusForbidden)
		return
	}
	u, err := a.Store.GetByEmail(r.Context(), email)
	if err != nil {
		slog.Error("greader ClientLogin lookup", "err", err)
		http.Error(w, "Error=BadAuthentication", http.StatusForbidden)
		return
	}
	if u == nil || u.Email == nil || !strings.EqualFold(*u.Email, email) {
		observeClientLogin(false)
		http.Error(w, "Error=BadAuthentication", http.StatusForbidden)
		return
	}
	credID, ok, err := a.Store.VerifySecretForUser(r.Context(), u.ID, passwd)
	if err != nil {
		slog.Error("greader ClientLogin verify", "err", err)
		observeClientLogin(false)
		http.Error(w, "Error=BadAuthentication", http.StatusForbidden)
		return
	}
	if !ok {
		observeClientLogin(false)
		http.Error(w, "Error=BadAuthentication", http.StatusForbidden)
		return
	}
	auth, _, err := a.Store.CreateGreaderSession(r.Context(), u.ID, credID)
	if err != nil {
		slog.Error("greader ClientLogin session", "err", err)
		observeClientLogin(false)
		http.Error(w, "Error=BadAuthentication", http.StatusForbidden)
		return
	}
	// FeedMe (Ktor) repeatedly sent Authorization auth=null after ClientLogin
	// 200 — it never extracted Auth from our body. FreshRSS's working shape is
	// exactly two lines (SID + Auth), id/hex, no LSID, no expires_in. Match that.
	// Prefix: alphanumeric local-part of email (fallback "user").
	prefix := "user"
	if u.Email != nil {
		local := strings.SplitN(*u.Email, "@", 2)[0]
		var b strings.Builder
		for _, r := range local {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
				b.WriteRune(r)
			}
		}
		if b.Len() > 0 {
			prefix = b.String()
		}
	}
	authID := prefix + "/" + auth
	observeClientLogin(true)
	if wantJSON(r) {
		// Rare; FeedMe uses text/plain ClientLogin.
		writeJSON(w, http.StatusOK, map[string]any{
			"SID":  authID,
			"Auth": authID,
		})
		return
	}
	body := fmt.Sprintf("SID=%s\nAuth=%s\n", authID, authID)
	writePlain(w, http.StatusOK, body)
}
