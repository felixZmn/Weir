package auth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/felix/weir/internal/api/auth"
	"github.com/felix/weir/internal/store"
	"github.com/google/uuid"
)

type stubUsers struct{}

func (stubUsers) UpsertByOIDCSub(ctx context.Context, sub string, email *string) (*store.User, error) {
	return &store.User{ID: uuid.New(), OIDCSub: sub, Email: email}, nil
}

func TestMiddlewareMissingBearer(t *testing.T) {
	v := &auth.Verifier{} // unused when header missing
	h := auth.Middleware(v, stubUsers{})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not reach handler")
	}))
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", rr.Code)
	}
}
