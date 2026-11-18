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
	return &Verifier{verifier: v, audience: aud}, nil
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
				r.Host = base.Host
				// Preserve original Host for virtual hosts if needed
				if r.Header.Get("Host") == "" {
					r.Header.Set("Host", iss.Host)
				}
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
