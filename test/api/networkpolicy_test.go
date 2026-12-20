package api_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAPINetworkPolicyNoOpenEgress(t *testing.T) {
	candidates := []string{
		filepath.Join("charts", "weir", "templates", "networkpolicy-api.yaml"),
		filepath.Join("..", "..", "charts", "weir", "templates", "networkpolicy-api.yaml"),
	}
	var b []byte
	var err error
	for _, path := range candidates {
		b, err = os.ReadFile(path)
		if err == nil {
			break
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if strings.Contains(s, "0.0.0.0/0") {
		t.Fatal("API NetworkPolicy must not allow general internet egress 0.0.0.0/0")
	}
	if !strings.Contains(s, "issuerCIDR") {
		t.Fatal("expected issuerCIDR-gated OIDC egress")
	}
	if !strings.Contains(s, "issuerEgress") {
		t.Fatal("expected issuerEgress gateway OIDC egress")
	}
	if !strings.Contains(s, "app.kubernetes.io/component: api") {
		t.Fatal("expected api component selector")
	}
}
