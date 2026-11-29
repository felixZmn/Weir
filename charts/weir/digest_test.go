package chart_test

import (
	"os/exec"
	"strings"
	"testing"
)

func TestDigestRender(t *testing.T) {
	if _, err := exec.LookPath("helm"); err != nil {
		t.Skip("helm not on PATH")
	}
	plain := renderChart(t)
	for _, kind := range []string{"component: operator", "component: api"} {
		doc := documentWith(plain, kind, "kind: Deployment")
		if doc == "" {
			t.Fatalf("missing deployment %s", kind)
		}
		if !strings.Contains(doc, "ghcr.io/felixzmn/weir:latest") {
			t.Fatalf("%s did not render the tag:\n%s", kind, doc)
		}
	}
	retire := documentWith(plain, "name: retire", "kind: Job")
	if retire == "" || !strings.Contains(retire, "ghcr.io/felixzmn/weir:latest") {
		t.Fatalf("retire job did not render the tag:\n%s", retire)
	}
	if !strings.Contains(plain, "postgres:16-alpine") {
		t.Fatal("migration image was rewritten")
	}

	pinned := renderChart(t, "--set", "image.digest=sha256:abc", "--set", "api.image.digest=sha256:def")
	operator := documentWith(pinned, "component: operator", "kind: Deployment")
	api := documentWith(pinned, "component: api", "kind: Deployment")
	retire = documentWith(pinned, "name: retire", "kind: Job")
	if !strings.Contains(operator, "ghcr.io/felixzmn/weir@sha256:abc") {
		t.Fatalf("operator digest:\n%s", operator)
	}
	if !strings.Contains(retire, "ghcr.io/felixzmn/weir@sha256:abc") {
		t.Fatalf("retire digest:\n%s", retire)
	}
	if !strings.Contains(api, "ghcr.io/felixzmn/weir@sha256:def") {
		t.Fatalf("api digest:\n%s", api)
	}
	if strings.Contains(api, "sha256:abc") {
		t.Fatalf("api inherited the operator digest:\n%s", api)
	}
	if !strings.Contains(pinned, "postgres:16-alpine") {
		t.Fatal("migration image changed when digests were set")
	}
}

func renderChart(t *testing.T, extra ...string) string {
	t.Helper()
	args := []string{"template", "weir", "charts/weir", "--namespace", "weir",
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
