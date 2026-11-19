package auth

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
)

// Config holds required OIDC resource-server settings.
type Config struct {
	Issuer string
	// DiscoveryURL optionally overrides where discovery is fetched
	// (e.g. in-cluster HTTP Service) while Issuer remains the token `iss` value.
	DiscoveryURL string
	// RewriteBase, when set, rewrites HTTPS requests to Issuer's host toward this
	// in-cluster HTTP base (scheme://host[:port]) so JWKS works without hairpin TLS.
	RewriteBase string
	Audience    string
}

// Verifier validates bearer access tokens via discovery/JWKS.
type Verifier struct {
	verifier *oidc.IDTokenVerifier
	audience string
	origins  []string
}

// ConnectOrigins are the origins of endpoints present in the discovery
// document this verifier already loaded.
func (v *Verifier) ConnectOrigins() []string {
	if v == nil {
		return nil
	}
	out := make([]string, len(v.origins))
	copy(out, v.origins)
	return out
}

// NewVerifier creates an OIDC token verifier. Audience is required.
func NewVerifier(ctx context.Context, cfg Config) (*Verifier, error) {
	issuer := strings.TrimSpace(cfg.Issuer)
	aud := strings.TrimSpace(cfg.Audience)
	if issuer == "" {
		return nil, fmt.Errorf("auth issuer is required")
	}
	if aud == "" {
		return nil, fmt.Errorf("auth audience is required")
	}
	discover := strings.TrimSpace(cfg.DiscoveryURL)
	if discover == "" {
		discover = issuer
	}

	if rb := strings.TrimSpace(cfg.RewriteBase); rb != "" {
		client, err := rewritingClient(issuer, rb)
		if err != nil {
			return nil, err
		}
		ctx = oidc.ClientContext(ctx, client)
	}

	if discover != issuer {
		ctx = oidc.InsecureIssuerURLContext(ctx, issuer)
	}
	provider, err := oidc.NewProvider(ctx, discover)
	if err != nil {
		return nil, fmt.Errorf("oidc provider: %w", err)
	}
	v := provider.Verifier(&oidc.Config{
		ClientID:             aud,
		SupportedSigningAlgs: []string{"RS256", "ES256", "PS256"},
	})
	return &Verifier{verifier: v, audience: aud, origins: discoveryOrigins(provider)}, nil
}

func discoveryOrigins(provider *oidc.Provider) []string {
	var disc struct {
		AuthorizationEndpoint string `json:"authorization_endpoint"`
		TokenEndpoint         string `json:"token_endpoint"`
		UserinfoEndpoint      string `json:"userinfo_endpoint"`
		JwksURI               string `json:"jwks_uri"`
		RevocationEndpoint    string `json:"revocation_endpoint"`
		EndSessionEndpoint    string `json:"end_session_endpoint"`
	}
	_ = provider.Claims(&disc)
	seen := map[string]struct{}{}
	var out []string
	for _, raw := range []string{
		disc.AuthorizationEndpoint, disc.TokenEndpoint, disc.UserinfoEndpoint,
		disc.JwksURI, disc.RevocationEndpoint, disc.EndSessionEndpoint,
	} {
		u, err := url.Parse(strings.TrimSpace(raw))
		if err != nil || u.Scheme == "" || u.Host == "" {
			continue
		}
		origin := u.Scheme + "://" + u.Host
		if _, ok := seen[origin]; ok {
			continue
		}
		seen[origin] = struct{}{}
		out = append(out, origin)
	}
	return out
}

func rewritingClient(issuer, rewriteBase string) (*http.Client, error) {
	iss, err := url.Parse(issuer)
	if err != nil || iss.Host == "" {
		return nil, fmt.Errorf("invalid issuer url")
	}
	base, err := url.Parse(rewriteBase)
	if err != nil || base.Scheme == "" || base.Host == "" {
		return nil, fmt.Errorf("invalid rewrite base url")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	return &http.Client{
		Timeout: 15 * time.Second,
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			r := req.Clone(req.Context())
			if r.URL.Host == iss.Host || r.Host == iss.Host {
				r.URL.Scheme = base.Scheme
				r.URL.Host = base.Host
				// Dial the in-cluster service, but keep the public issuer Host
				// and scheme so the discovery document names browser-reachable endpoints.
				r.Host = iss.Host
				r.Header.Set("X-Forwarded-Proto", iss.Scheme)
				r.Header.Set("X-Forwarded-Host", iss.Host)
			}
			return transport.RoundTrip(r)
		}),
	}, nil
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Claims are standard claims we care about.
type Claims struct {
	Subject string
	Email   string
}

// VerifyBearer validates a raw JWT and returns claims. Missing sub is an error.
func (v *Verifier) VerifyBearer(ctx context.Context, raw string) (*Claims, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("empty token")
	}
	tok, err := v.verifier.Verify(ctx, raw)
	if err != nil {
		return nil, err
	}
	var c struct {
		Sub   string `json:"sub"`
		Email string `json:"email"`
	}
	if err := tok.Claims(&c); err != nil {
		return nil, err
	}
	if c.Sub == "" {
		return nil, fmt.Errorf("missing sub claim")
	}
	return &Claims{Subject: c.Sub, Email: c.Email}, nil
}
