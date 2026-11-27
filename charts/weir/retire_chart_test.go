package chart_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRetireChart(t *testing.T) {
	if _, err := exec.LookPath("helm"); err != nil {
		t.Skip("helm not on PATH")
	}
	root := filepath.Join("..", "..")
	if _, err := os.Stat(filepath.Join("crds", "weir.rss_subscriptions.yaml")); !os.IsNotExist(err) {
		t.Fatal("charts/weir/crds/weir.rss_subscriptions.yaml is still present")
	}
	if _, err := os.Stat(filepath.Join("crds", "weir.rss_feeds.yaml")); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("helm", "template", "weir", "charts/weir", "--namespace", "weir",
		"--set", "auth.issuer=https://idp.example/application/o/weir/",
		"--set", "auth.audience=weir-reader")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("helm template: %v\n%s", err, out)
	}
	rendered := string(out)
	if strings.Contains(rendered, "name: subscriptions.weir.rss") {
		t.Fatal("rendered a Subscription CRD")
	}
	for _, doc := range strings.Split(rendered, "\n---\n") {
		if !strings.Contains(doc, "\nkind: Role\n") && !strings.HasPrefix(doc, "kind: Role\n") {
			continue
		}
		if strings.Contains(doc, "crd-retire") {
			continue
		}
		if !strings.Contains(doc, "feeds") {
			t.Fatalf("role missing feeds:\n%s", doc)
		}
		if strings.Contains(doc, "subscriptions") {
			t.Fatalf("role still grants subscriptions:\n%s", doc)
		}
	}
	job := jobDocument(rendered)
	if job == "" {
		t.Fatal("retire job not rendered")
	}
	for _, want := range []string{
		"--retire-subscription-crd",
		"helm.sh/hook: post-install,post-upgrade",
		`helm.sh/hook-weight: "10"`,
		"serviceAccountName: weir-crd-retire",
	} {
		if !strings.Contains(job, want) {
			t.Fatalf("job missing %q", want)
		}
	}
	if strings.Contains(job, "serviceAccountName: weir-operator") {
		t.Fatal("retire job uses the operator service account")
	}
}

func jobDocument(rendered string) string {
	for _, doc := range strings.Split(rendered, "\n---\n") {
		if strings.Contains(doc, "--retire-subscription-crd") {
			return doc
		}
	}
	return ""
}
