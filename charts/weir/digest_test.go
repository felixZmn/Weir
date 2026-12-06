package chart_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	operatorRepo = "ghcr.io/felixzmn/weir/operator"
	apiRepo      = "ghcr.io/felixzmn/weir/api"
)

func requireHelm(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("helm"); err != nil {
		t.Skip("helm not on PATH")
	}
}

// operatorImages are the documents that run the operator image.
func operatorImages(t *testing.T, rendered string) (operator, api, retire string) {
	t.Helper()
	operator = documentWith(rendered, "component: operator", "kind: Deployment")
	api = documentWith(rendered, "component: api", "kind: Deployment")
	retire = documentWith(rendered, "name: retire", "kind: Job")
	if operator == "" || api == "" || retire == "" {
		t.Fatalf("missing operator, api, or retire document:\n%s", rendered)
	}
	return operator, api, retire
}

func TestPlaceholderRender(t *testing.T) {
	requireHelm(t)
	plain := renderChart(t, "charts/weir")
	operator, api, retire := operatorImages(t, plain)
	for name, want := range map[string]struct{ doc, image string }{
		"operator": {operator, operatorRepo + ":0.0.0-dev"},
		"retire":   {retire, operatorRepo + ":0.0.0-dev"},
		"api":      {api, apiRepo + ":0.0.0-dev"},
	} {
		if !strings.Contains(want.doc, want.image) {
			t.Fatalf("%s did not render %s:\n%s", name, want.image, want.doc)
		}
	}
	if strings.Contains(plain, ":latest") {
		t.Fatal("a floating latest tag is rendered")
	}
	if !strings.Contains(plain, "postgres:16-alpine") {
		t.Fatal("migration image was rewritten")
	}
}

func TestPackagedChartDefaultsToAppVersion(t *testing.T) {
	requireHelm(t)
	tgz := packageChart(t, "9.9.9")
	rendered := renderChart(t, tgz)
	operator, api, retire := operatorImages(t, rendered)
	for name, want := range map[string]struct{ doc, image string }{
		"operator": {operator, operatorRepo + ":9.9.9"},
		"retire":   {retire, operatorRepo + ":9.9.9"},
		"api":      {api, apiRepo + ":9.9.9"},
	} {
		if !strings.Contains(want.doc, want.image) {
			t.Fatalf("%s did not render %s:\n%s", name, want.image, want.doc)
		}
	}
	if strings.Contains(rendered, "0.0.0-dev") {
		t.Fatal("the placeholder leaked into a packaged chart")
	}
	if !strings.Contains(rendered, "postgres:16-alpine") {
		t.Fatal("migration image changed in a packaged chart")
	}
}

func TestTagOverrides(t *testing.T) {
	requireHelm(t)
	tgz := packageChart(t, "9.9.9")
	rendered := renderChart(t, tgz, "--set", "image.tag=1.2.3", "--set", "api.image.tag=4.5.6")
	operator, api, retire := operatorImages(t, rendered)
	if !strings.Contains(operator, operatorRepo+":1.2.3") || !strings.Contains(retire, operatorRepo+":1.2.3") {
		t.Fatalf("operator tag override:\n%s\n%s", operator, retire)
	}
	if !strings.Contains(api, apiRepo+":4.5.6") {
		t.Fatalf("api tag override:\n%s", api)
	}

	// An explicit operator tag must not leak into the API image.
	rendered = renderChart(t, tgz, "--set", "image.tag=1.2.3")
	_, api, _ = operatorImages(t, rendered)
	if !strings.Contains(api, apiRepo+":9.9.9") {
		t.Fatalf("api should still follow appVersion:\n%s", api)
	}
}

func TestDigestOverrides(t *testing.T) {
	requireHelm(t)
	tgz := packageChart(t, "9.9.9")
	pinned := renderChart(t, tgz, "--set", "image.digest=sha256:abc", "--set", "api.image.digest=sha256:def")
	operator, api, retire := operatorImages(t, pinned)
	if !strings.Contains(operator, operatorRepo+"@sha256:abc") {
		t.Fatalf("operator digest:\n%s", operator)
	}
	if !strings.Contains(retire, operatorRepo+"@sha256:abc") {
		t.Fatalf("retire digest:\n%s", retire)
	}
	if !strings.Contains(api, apiRepo+"@sha256:def") {
		t.Fatalf("api digest:\n%s", api)
	}
	if strings.Contains(api, "sha256:abc") {
		t.Fatalf("api inherited the operator digest:\n%s", api)
	}
	if !strings.Contains(pinned, "postgres:16-alpine") {
		t.Fatal("migration image changed when digests were set")
	}

	// A digest wins over a tag.
	both := renderChart(t, tgz, "--set", "image.digest=sha256:abc", "--set", "image.tag=1.2.3")
	operator, _, _ = operatorImages(t, both)
	if !strings.Contains(operator, operatorRepo+"@sha256:abc") || strings.Contains(operator, ":1.2.3") {
		t.Fatalf("digest should win over tag:\n%s", operator)
	}
}

func TestAPIRepositoryFallback(t *testing.T) {
	requireHelm(t)
	tgz := packageChart(t, "9.9.9")
	rendered := renderChart(t, tgz, "--set", "api.image.repository=")
	_, api, _ := operatorImages(t, rendered)
	if !strings.Contains(api, operatorRepo+":9.9.9") {
		t.Fatalf("empty api.image.repository should fall back to image.repository:\n%s", api)
	}
}

// packageChart packages charts/weir with the release stamp into a temp dir.
func packageChart(t *testing.T, version string) string {
	t.Helper()
	dest := t.TempDir()
	cmd := exec.Command("helm", "package", "charts/weir",
		"--version", version, "--app-version", version, "--destination", dest)
	cmd.Dir = "../.."
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("helm package: %v\n%s", err, out)
	}
	return filepath.Join(dest, "weir-"+version+".tgz")
}

// renderChart renders a chart directory (relative to the repo root) or a
// packaged archive (absolute path).
func renderChart(t *testing.T, chart string, extra ...string) string {
	t.Helper()
	args := []string{"template", "weir", chart, "--namespace", "weir",
		"--set", "auth.issuer=https://idp.example/application/o/weir/",
		"--set", "auth.audience=weir-reader"}
	args = append(args, extra...)
	cmd := exec.Command("helm", args...)
	cmd.Dir = "../.."
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("helm template: %v\n%s", err, out)
	}
	return string(out)
}

func documentWith(rendered string, needles ...string) string {
	for _, doc := range strings.Split(rendered, "\n---\n") {
		ok := true
		for _, needle := range needles {
			if !strings.Contains(doc, needle) {
				ok = false
				break
			}
		}
		if ok {
			return doc
		}
	}
	return ""
}
