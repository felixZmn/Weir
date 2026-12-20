package chart_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAPINetworkPolicyIssuerEgress(t *testing.T) {
	requireHelm(t)
	values := filepath.Join(t.TempDir(), "issuer-egress.yaml")
	if err := os.WriteFile(values, []byte(`
auth:
  issuerEgress:
    - namespace: envoy
      podSelector:
        app.kubernetes.io/name: envoy
        gateway.envoyproxy.io/owning-gateway-name: public
      ports: [80, 443, 10080, 10443]
`), 0o644); err != nil {
		t.Fatal(err)
	}
	rendered := renderChart(t, "charts/weir", "--values", values)
	doc := documentWith(rendered, "kind: NetworkPolicy", "component: api")
	if doc == "" {
		t.Fatal("rendered API NetworkPolicy missing")
	}
	for _, want := range []string{
		"kubernetes.io/metadata.name: \"envoy\"",
		"app.kubernetes.io/name: envoy",
		"gateway.envoyproxy.io/owning-gateway-name: public",
		"port: 10443",
		"port: 10080",
	} {
		if !strings.Contains(doc, want) {
			t.Fatalf("API NetworkPolicy missing %q:\n%s", want, doc)
		}
	}
}

func TestAPINetworkPolicyOmitsIssuerEgressByDefault(t *testing.T) {
	requireHelm(t)
	rendered := renderChart(t, "charts/weir")
	doc := documentWith(rendered, "kind: NetworkPolicy", "component: api")
	if doc == "" {
		t.Fatal("rendered API NetworkPolicy missing")
	}
	if strings.Contains(doc, "port: 10443") {
		t.Fatalf("default API NetworkPolicy should not open gateway DNAT ports:\n%s", doc)
	}
}
