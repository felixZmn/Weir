package auth

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/felix/weir/internal/store"
	"github.com/google/uuid"
)

type ctxKey int

const principalKey ctxKey = 1

// Principal is the authenticated API caller.
type Principal struct {
	UserID  uuid.UUID
	Subject string
	Email   *string
}

// UserStore provisions/loads users by OIDC sub.
type UserStore interface {
	UpsertByOIDCSub(ctx context.Context, sub string, email *string) (*store.User, error)
}

// Middleware validates Bearer JWTs and auto-provisions users.
func Middleware(v *Verifier, users UserStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if h == "" || !strings.HasPrefix(strings.ToLower(h), "bearer ") {
				writeUnauthorized(w)
				return
			}
			raw := strings.TrimSpace(h[len("Bearer "):])
			claims, err := v.VerifyBearer(r.Context(), raw)
			if err != nil {
				slog.Warn("auth verify failed", "err", err)
				writeUnauthorized(w)
				return
			}
			var email *string
			if claims.Email != "" {
				e := claims.Email
				email = &e
			}
			u, err := users.UpsertByOIDCSub(r.Context(), claims.Subject, email)
			if err != nil {
				slog.Error("auth provision failed", "err", err)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]string{"error": "internal error"})
				return
			}
			if u == nil {
				slog.Error("auth provision returned nil user")
				writeUnauthorized(w)
				return
			}
			p := Principal{UserID: u.ID, Subject: u.OIDCSub, Email: u.Email}
			ctx := context.WithValue(r.Context(), principalKey, p)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// FromContext returns the authenticated principal.
func FromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey).(Principal)
	return p, ok
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
}
