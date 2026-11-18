package api_test

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

// testOIDC is a minimal generic OIDC discovery + JWKS issuer for tests (not a product SDK).
type testOIDC struct {
	Server   *httptest.Server
	Issuer   string
	Audience string
	key      *rsa.PrivateKey
	kid      string
}

func startTestOIDC(audience string) (*testOIDC, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}
	t := &testOIDC{Audience: audience, key: key, kid: "test-key"}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                                t.Issuer,
			"jwks_uri":                              t.Issuer + "/keys",
			"id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, r *http.Request) {
		n := base64.RawURLEncoding.EncodeToString(key.N.Bytes())
		e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes())
		_ = json.NewEncoder(w).Encode(map[string]any{
			"keys": []map[string]string{{
				"kty": "RSA", "use": "sig", "alg": "RS256", "kid": t.kid, "n": n, "e": e,
			}},
		})
	})
	t.Server = httptest.NewServer(mux)
	t.Issuer = t.Server.URL
	return t, nil
}

func (t *testOIDC) Close() { t.Server.Close() }

func (t *testOIDC) Token(sub string, opts ...func(*jwt.Claims)) (string, error) {
	return t.TokenWithEmail(sub, "", opts...)
}

func (t *testOIDC) TokenWithEmail(sub, email string, opts ...func(*jwt.Claims)) (string, error) {
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: t.key}, (&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", t.kid))
	if err != nil {
		return "", err
	}
	now := time.Now()
	claims := jwt.Claims{
		Issuer:   t.Issuer,
		Subject:  sub,
		Audience: jwt.Audience{t.Audience},
		IssuedAt: jwt.NewNumericDate(now),
		Expiry:   jwt.NewNumericDate(now.Add(time.Hour)),
	}
	for _, o := range opts {
		o(&claims)
	}
	builder := jwt.Signed(signer).Claims(claims)
	if email != "" {
		builder = builder.Claims(map[string]any{"email": email})
	}
	return builder.Serialize()
}

func withAudience(aud string) func(*jwt.Claims) {
	return func(c *jwt.Claims) { c.Audience = jwt.Audience{aud} }
}

func withExpiry(t time.Time) func(*jwt.Claims) {
	return func(c *jwt.Claims) { c.Expiry = jwt.NewNumericDate(t) }
}

func withIssuer(iss string) func(*jwt.Claims) {
	return func(c *jwt.Claims) { c.Issuer = iss }
}

func withSubject(sub string) func(*jwt.Claims) {
	return func(c *jwt.Claims) { c.Subject = sub }
}
