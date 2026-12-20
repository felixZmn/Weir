package greader

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/felix/weir/internal/store"
	"github.com/google/uuid"
)

func TestParseGoogleLoginAuthCandidates(t *testing.T) {
	cases := []struct {
		in, want, reason string
	}{
		{"", "", "missing_header"},
		{"Bearer abc", "", "bad_scheme"},
		{"GoogleLogin abc", "", "bad_scheme"},
		{"GoogleLogin auth=", "", "empty_token"},
		{"GoogleLogin auth=tok", "tok", ""},
		{"GoogleLogin auth=user/tok", "tok", ""},
		{"GoogleLogin auth=felix@x.com/tok", "tok", ""},
		{"GoogleLogin Auth=tok", "tok", ""},
		{"googlelogin auth=tok", "tok", ""},
		{"GoogleLogin auth=user/", "user/", ""}, // suffix empty → fall back to other candidates
	}
	for _, tc := range cases {
		cands, _, reason := parseGoogleLoginAuthCandidates(tc.in)
		got := ""
		if len(cands) > 0 {
			got = cands[0]
		}
		if got != tc.want || reason != tc.reason {
			t.Fatalf("%q: got (%q,%q) want (%q,%q)", tc.in, got, reason, tc.want, tc.reason)
		}
	}
}

type stubSessionStore struct{}

func (stubSessionStore) GetValidGreaderSessionByAuth(context.Context, string) (*store.GreaderSession, error) {
	return nil, nil
}

func (stubSessionStore) GetUserByID(context.Context, uuid.UUID) (*store.User, error) {
	return nil, nil
}

func TestAuthMiddlewareDoesNotLogToken(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	handler := authMiddleware(stubSessionStore{})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("unauthenticated request reached the next handler")
	}))

	secrets := []string{"shortok", "null", "very-secret-session-token-value"}
	for _, secret := range secrets {
		buf.Reset()
		req := httptest.NewRequest(http.MethodGet, "/reader/api/0/token", nil)
		req.Header.Set("Authorization", "GoogleLogin auth="+secret)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%q: status %d", secret, rec.Code)
		}
		logged := buf.String()
		if strings.Contains(logged, secret) {
			t.Fatalf("rejected token %q appeared in logs: %s", secret, logged)
		}
		if !strings.Contains(logged, "session_miss") {
			t.Fatalf("expected session_miss log, got %s", logged)
		}
	}
}
