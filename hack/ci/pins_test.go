package ci_test

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func readFile(t *testing.T, root, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func parseEnv(t *testing.T, root, rel string) map[string]string {
	t.Helper()
	out := map[string]string{}
	sc := bufio.NewScanner(strings.NewReader(readFile(t, root, rel)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			t.Fatalf("%s: malformed line %q", rel, line)
		}
		out[key] = val
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func goModVersion(t *testing.T, root string) string {
	t.Helper()
	for _, line := range strings.Split(readFile(t, root, "go.mod"), "\n") {
		if strings.HasPrefix(line, "go ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "go "))
		}
	}
	t.Fatal("go directive missing")
	return ""
}

func TestWorkflowGoVersionMatchesGoMod(t *testing.T) {
	root := repoRoot(t)
	want := goModVersion(t, root)
	re := regexp.MustCompile(`go-version:\s*"([^"]+)"`)
	for _, rel := range []string{".github/workflows/delivery.yml", ".github/workflows/codeql.yml"} {
		matches := re.FindAllStringSubmatch(readFile(t, root, rel), -1)
		if len(matches) == 0 {
			t.Fatalf("%s has no go-version pin", rel)
		}
		for _, m := range matches {
			if m[1] != want {
				t.Errorf("%s go-version %s does not match go.mod %s", rel, m[1], want)
			}
		}
	}
}

func TestDeliveryUsesPinnedCITools(t *testing.T) {
	root := repoRoot(t)
	pins := parseEnv(t, root, "hack/ci-versions.env")
	for _, key := range []string{"SETUP_ENVTEST_VERSION", "CRANE_VERSION", "KO_VERSION", "HELM_VERSION", "GOVULNCHECK_VERSION", "GOLANGCI_LINT_VERSION"} {
		if pins[key] == "" {
			t.Errorf("hack/ci-versions.env missing %s", key)
		}
	}
	delivery := readFile(t, root, ".github/workflows/delivery.yml")
	if !strings.Contains(delivery, "hack/ci-versions.env") {
		t.Fatal("delivery.yml must load hack/ci-versions.env")
	}
	if !strings.Contains(delivery, "govulncheck") {
		t.Fatal("delivery.yml must run govulncheck")
	}
	if !strings.Contains(delivery, "make lint") {
		t.Fatal("delivery.yml must run make lint")
	}
	for _, hardcoded := range []string{
		"setup-envtest@v",
		"crane@v",
		"ko@v",
		`version: "v3.`,
	} {
		if strings.Contains(delivery, hardcoded) {
			t.Errorf("delivery.yml still hardcodes %s; load hack/ci-versions.env instead", hardcoded)
		}
	}
}

func TestImagePinsMatchConsumers(t *testing.T) {
	root := repoRoot(t)
	pins := parseEnv(t, root, "hack/image-pins.env")
	values := readFile(t, root, "charts/weir/values.yaml")
	if !strings.Contains(values, "repository: "+pins["MIGRATE_POSTGRES_REPOSITORY"]) {
		t.Errorf("charts/weir/values.yaml migrate repository does not match hack/image-pins.env")
	}
	if !strings.Contains(values, `tag: "`+pins["MIGRATE_POSTGRES_TAG"]+`"`) {
		t.Errorf("charts/weir/values.yaml migrate tag does not match hack/image-pins.env")
	}
	if !strings.Contains(values, "postgresVersion: "+pins["DATABASE_POSTGRES_VERSION"]) {
		t.Errorf("charts/weir/values.yaml postgresVersion does not match hack/image-pins.env")
	}
	if !strings.Contains(readFile(t, root, "Makefile"), pins["E2E_POSTGRES_IMAGE"]) {
		t.Errorf("Makefile e2e Postgres image does not match hack/image-pins.env")
	}
	if !strings.Contains(readFile(t, root, "test/oidc/compose.yaml"), pins["MOCK_OAUTH_IMAGE"]) {
		t.Errorf("test/oidc/compose.yaml image does not match hack/image-pins.env")
	}
}
