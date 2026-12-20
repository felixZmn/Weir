package greader

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode"

	"github.com/felix/weir/internal/store"
	"github.com/google/uuid"
)

type ctxKey int

const sessionKey ctxKey = 1

// SessionPrincipal is the authenticated greader caller.
type SessionPrincipal struct {
	UserID    uuid.UUID
	SessionID uuid.UUID
	Email     *string
}

// FromContext returns the greader session principal.
func FromContext(ctx context.Context) (SessionPrincipal, bool) {
	p, ok := ctx.Value(sessionKey).(SessionPrincipal)
	return p, ok
}

// sessionStore is the session lookup AuthMiddleware needs.
type sessionStore interface {
	GetValidGreaderSessionByAuth(ctx context.Context, auth string) (*store.GreaderSession, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*store.User, error)
}

// AuthMiddleware validates GoogleLogin Auth header.
func AuthMiddleware(st *store.Store) func(http.Handler) http.Handler {
	return authMiddleware(st)
}

func authMiddleware(st sessionStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw := r.Header.Get("Authorization")
			candidates, meta, reason := parseGoogleLoginAuthCandidates(raw)
			if len(candidates) == 0 {
				slog.Info("greader auth rejected",
					"reason", reason,
					"path", r.URL.Path,
					"ua", r.UserAgent(),
					"auth_header_present", raw != "",
					"auth_shape", meta,
				)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			var sess *store.GreaderSession
			for _, authTok := range candidates {
				s, err := st.GetValidGreaderSessionByAuth(r.Context(), authTok)
				if err == nil && s != nil {
					sess = s
					break
				}
			}
			if sess == nil {
				slog.Info("greader auth rejected",
					"reason", "session_miss",
					"path", r.URL.Path,
					"ua", r.UserAgent(),
					"auth_header_present", true,
					"auth_shape", meta,
					"candidates", len(candidates),
				)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			user, err := st.GetUserByID(r.Context(), sess.UserID)
			if err != nil || user == nil {
				slog.Info("greader auth rejected",
					"reason", "user_miss",
					"path", r.URL.Path,
					"ua", r.UserAgent(),
				)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			p := SessionPrincipal{UserID: sess.UserID, SessionID: sess.ID, Email: user.Email}
			ctx := context.WithValue(r.Context(), sessionKey, p)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// parseGoogleLoginAuth keeps the primary (after last '/') token for tests/callers.
func parseGoogleLoginAuth(h string) (token string, reason string) {
	cands, _, reason := parseGoogleLoginAuthCandidates(h)
	if len(cands) == 0 {
		return "", reason
	}
	return cands[0], ""
}

// parseGoogleLoginAuthCandidates extracts possible session tokens from Authorization.
// Accepts "GoogleLogin auth=<token>" and "GoogleLogin auth=<email>/<token>".
// Never logs the secret; returns only shape metadata for diagnostics.
func parseGoogleLoginAuthCandidates(h string) (candidates []string, shape string, reason string) {
	h = strings.TrimSpace(h)
	if h == "" {
		return nil, "empty", "missing_header"
	}
	lower := strings.ToLower(h)
	const needle = "googlelogin "
	if !strings.HasPrefix(lower, needle) {
		return nil, schemeShape(h), "bad_scheme"
	}
	rest := strings.TrimSpace(h[len(needle):])
	lowerRest := strings.ToLower(rest)
	if !strings.HasPrefix(lowerRest, "auth=") {
		return nil, "googlelogin_no_auth", "bad_scheme"
	}
	val := strings.TrimSpace(rest[len("auth="):])
	val = strings.Trim(val, "\"'")
	if val == "" {
		return nil, "auth_empty", "empty_token"
	}
	if dec, err := url.QueryUnescape(val); err == nil && dec != "" {
		val = dec
	}
	shape = authValueShape(val)
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		for _, e := range candidates {
			if e == s {
				return
			}
		}
		candidates = append(candidates, s)
	}
	// Prefer token after last '/'; also try full value and first segment
	// (clients disagree on email/token vs bare Auth).
	if i := strings.LastIndex(val, "/"); i >= 0 {
		add(val[i+1:])
		add(val)
		add(val[:i])
	} else {
		add(val)
	}
	if len(candidates) == 0 {
		return nil, shape, "empty_token"
	}
	return candidates, shape, ""
}

func schemeShape(h string) string {
	fields := strings.Fields(h)
	if len(fields) == 0 {
		return "empty"
	}
	return "scheme:" + strings.ToLower(fields[0])
}

func authValueShape(val string) string {
	nSlash := strings.Count(val, "/")
	hasAt := strings.Contains(val, "@")
	tail := val
	if i := strings.LastIndex(val, "/"); i >= 0 {
		tail = val[i+1:]
	}
	alnum := 0
	for _, r := range val {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			alnum++
		}
	}
	return "len=" + strconv.Itoa(len(val)) +
		" slash=" + strconv.Itoa(nSlash) +
		" at=" + bool01(hasAt) +
		" hexish=" + bool01(isHexish(tail)) +
		" alnum=" + strconv.Itoa(alnum)
}

func isHexish(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return false
		}
	}
	return true
}

func bool01(v bool) string {
	if v {
		return "1"
	}
	return "0"
}
