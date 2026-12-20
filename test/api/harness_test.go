package api_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	weirv1a1 "github.com/felix/weir/api/v1alpha1"
	"github.com/felix/weir/internal/api/auth"
	"github.com/felix/weir/internal/api/feedbridge"
	"github.com/felix/weir/internal/api/httpserver"
	"github.com/felix/weir/internal/store"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/jackc/pgx/v5/pgxpool"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

type harness struct {
	Pool     *pgxpool.Pool
	Store    *store.Store
	OIDC     *testOIDC
	Server   *httptest.Server
	Aud      string
	Verifier *auth.Verifier
	Bridge   *feedbridge.Bridge
}

func startHarness(t *testing.T) *harness {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := store.NewPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })

	stmts := []string{
		`CREATE TABLE IF NOT EXISTS items (
    id BIGSERIAL PRIMARY KEY,
    feed_id TEXT NOT NULL,
    item_key TEXT NOT NULL,
    title TEXT,
    link TEXT,
    published_at TIMESTAMPTZ,
    content_html TEXT,
    raw_guid TEXT,
    first_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (feed_id, item_key)
)`,
		`CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY,
    oidc_sub TEXT NOT NULL UNIQUE,
    email TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
)`,
		`CREATE TABLE IF NOT EXISTS folders (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, name)
)`,
		`CREATE TABLE IF NOT EXISTS subscriptions (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    url TEXT NOT NULL,
    normalized_url TEXT NOT NULL,
    feed_name TEXT NOT NULL,
    folder_id UUID REFERENCES folders(id) ON DELETE SET NULL,
    title TEXT,
    website TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, normalized_url)
)`,
		`ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS title TEXT`,
		`ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS website TEXT`,
		`CREATE TABLE IF NOT EXISTS article_states (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    item_id BIGINT NOT NULL REFERENCES items(id) ON DELETE CASCADE,
    read BOOLEAN NOT NULL DEFAULT FALSE,
    starred BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, item_id)
)`,
		`CREATE TABLE IF NOT EXISTS sync_credentials (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    label TEXT,
    secret_hash BYTEA NOT NULL,
    prefix TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at TIMESTAMPTZ
)`,
		`CREATE TABLE IF NOT EXISTS greader_sessions (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    credential_id UUID NOT NULL REFERENCES sync_credentials(id) ON DELETE CASCADE,
    auth_token_hash BYTEA NOT NULL,
    auth_token_prefix TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ
)`,
		`CREATE TABLE IF NOT EXISTS feed_icons (
    feed_id TEXT PRIMARY KEY,
    content BYTEA,
    media_type TEXT,
    source_kind TEXT,
    source_url TEXT,
    content_sha256 TEXT,
    website_url TEXT,
    candidates JSONB NOT NULL DEFAULT '[]'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT feed_icons_content_chk CHECK (
        (content IS NULL AND media_type IS NULL AND source_kind IS NULL AND content_sha256 IS NULL)
        OR
        (content IS NOT NULL AND media_type IS NOT NULL AND source_kind IS NOT NULL AND content_sha256 IS NOT NULL)
    ),
    CONSTRAINT feed_icons_size_chk CHECK (content IS NULL OR octet_length(content) <= 1000000),
    CONSTRAINT feed_icons_kind_chk CHECK (
        source_kind IS NULL OR source_kind IN ('feed-icon', 'feed-logo', 'site-favicon', 'host-favicon')
    ),
    CONSTRAINT feed_icons_type_chk CHECK (
        media_type IS NULL OR media_type IN (
            'image/png', 'image/jpeg', 'image/gif', 'image/webp', 'image/x-icon', 'image/svg+xml'
        )
    )
)`,
		`CREATE TABLE IF NOT EXISTS greader_edit_tokens (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    session_id UUID NOT NULL REFERENCES greader_sessions(id) ON DELETE CASCADE,
    token_hash BYTEA NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL
)`,
	}
	for _, s := range stmts {
		if _, err := pool.Exec(ctx, s); err != nil {
			t.Fatal(err)
		}
	}

	aud := "weir-api-test"
	oidc, err := startTestOIDC(aud)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(oidc.Close)

	v, err := auth.NewVerifier(ctx, auth.Config{Issuer: oidc.Issuer, Audience: aud})
	if err != nil {
		t.Fatal(err)
	}
	st := store.New(pool)
	scheme := runtime.NewScheme()
	if err := weirv1a1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	bridge := &feedbridge.Bridge{
		Client:    fake.NewClientBuilder().WithScheme(scheme).Build(),
		Namespace: "test",
	}
	srv := httptest.NewServer(httpserver.NewRouter(httpserver.Deps{
		Store: st, Verifier: v, Bridge: bridge, Issuer: oidc.Issuer, Audience: aud,
	}))
	t.Cleanup(srv.Close)
	return &harness{Pool: pool, Store: st, OIDC: oidc, Server: srv, Aud: aud, Verifier: v, Bridge: bridge}
}

func (h *harness) do(t *testing.T, method, path, sub, body string, opts ...func(*jwt.Claims)) *http.Response {
	t.Helper()
	tok, err := h.OIDC.Token(sub, opts...)
	if err != nil {
		t.Fatal(err)
	}
	var r *http.Request
	if body != "" {
		r, err = http.NewRequest(method, h.Server.URL+path, strings.NewReader(body))
	} else {
		r, err = http.NewRequest(method, h.Server.URL+path, nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	r.Header.Set("Authorization", "Bearer "+tok)
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func (h *harness) doRaw(t *testing.T, method, path, authHeader, body string) *http.Response {
	t.Helper()
	var r *http.Request
	var err error
	if body != "" {
		r, err = http.NewRequest(method, h.Server.URL+path, strings.NewReader(body))
	} else {
		r, err = http.NewRequest(method, h.Server.URL+path, nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if authHeader != "" {
		r.Header.Set("Authorization", authHeader)
	}
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

// feedPresent reports whether a Feed named name exists in the test namespace and is not deleting.
func feedPresent(t *testing.T, h *harness, name string) bool {
	t.Helper()
	var feed weirv1a1.Feed
	err := h.Bridge.Client.Get(context.Background(), types.NamespacedName{Namespace: "test", Name: name}, &feed)
	if apierrors.IsNotFound(err) {
		return false
	}
	if err != nil {
		t.Fatal(err)
	}
	return feed.DeletionTimestamp == nil
}

func readBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
