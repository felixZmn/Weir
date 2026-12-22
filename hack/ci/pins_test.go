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

func goModVersion(t *testing.T, root, rel string) string {
	t.Helper()
	for _, line := range strings.Split(readFile(t, root, rel), "\n") {
		if strings.HasPrefix(line, "go ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "go "))
		}
	}
	t.Fatalf("%s: go directive missing", rel)
	return ""
}

func goModRequire(t *testing.T, root, rel, module string) string {
	t.Helper()
	re := regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(module) + `\s+(v[^\s]+)`)
	m := re.FindStringSubmatch(readFile(t, root, rel))
	if m == nil {
		t.Fatalf("%s does not require %s", rel, module)
	}
	return m[1]
}

func minorVersion(t *testing.T, version string) string {
	t.Helper()
	version = strings.TrimPrefix(version, "v")
	parts := strings.Split(version, ".")
	if len(parts) < 2 {
		t.Fatalf("version %q has no minor component", version)
	}
	return parts[0] + "." + parts[1]
}

func TestWorkflowsUseGoVersionFile(t *testing.T) {
	root := repoRoot(t)
	for _, rel := range []string{".github/workflows/delivery.yml", ".github/workflows/codeql.yml"} {
		body := readFile(t, root, rel)
		if !strings.Contains(body, "go-version-file: go.mod") {
			t.Errorf("%s must set go-version-file: go.mod", rel)
		}
		if strings.Contains(body, `go-version: "`) {
			t.Errorf("%s still hardcodes go-version; use go-version-file instead", rel)
		}
	}
}

func TestToolsModulePinsCITools(t *testing.T) {
	root := repoRoot(t)
	wantGo := goModVersion(t, root, "go.mod")
	gotGo := goModVersion(t, root, "hack/tools/go.mod")
	if gotGo != wantGo {
		t.Errorf("hack/tools/go.mod go %s does not match root go.mod %s", gotGo, wantGo)
	}
	for _, module := range []string{
		"sigs.k8s.io/controller-runtime/tools/setup-envtest",
		"github.com/google/go-containerregistry",
		"github.com/google/ko",
		"helm.sh/helm/v3",
		"golang.org/x/vuln",
		"github.com/golangci/golangci-lint/v2",
	} {
		if goModRequire(t, root, "hack/tools/go.mod", module) == "" {
			t.Errorf("hack/tools/go.mod missing %s", module)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "hack/tools/install.sh")); err != nil {
		t.Fatal("hack/tools/install.sh missing")
	}
}

func TestDeliveryUsesToolsModule(t *testing.T) {
	root := repoRoot(t)
	delivery := readFile(t, root, ".github/workflows/delivery.yml")
	if strings.Contains(delivery, "hack/ci-versions.env") {
		t.Fatal("delivery.yml must not load hack/ci-versions.env")
	}
	if !strings.Contains(delivery, "hack/tools/install.sh") {
		t.Fatal("delivery.yml must install tools with hack/tools/install.sh")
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
		"azure/setup-helm@",
		`version: "v3.`,
	} {
		if strings.Contains(delivery, hardcoded) {
			t.Errorf("delivery.yml still hardcodes %s; install from hack/tools instead", hardcoded)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "hack/ci-versions.env")); err == nil {
		t.Fatal("hack/ci-versions.env must be removed")
	}
	if _, err := os.Stat(filepath.Join(root, "hack/update-pins.sh")); err == nil {
		t.Fatal("hack/update-pins.sh must be removed")
	}
	if _, err := os.Stat(filepath.Join(root, ".github/workflows/dependency-pins.yml")); err == nil {
		t.Fatal(".github/workflows/dependency-pins.yml must be removed")
	}
}

func TestKubernetesLibsMatchControllerRuntime(t *testing.T) {
	root := repoRoot(t)
	cr := minorVersion(t, goModRequire(t, root, "go.mod", "sigs.k8s.io/controller-runtime"))
	wantK8s, ok := map[string]string{
		"0.25": "0.37",
		"0.26": "0.38",
	}[cr]
	if !ok {
		t.Fatalf("no Kubernetes compatibility entry for controller-runtime %s", cr)
	}
	for _, module := range []string{"k8s.io/api", "k8s.io/apimachinery", "k8s.io/client-go"} {
		got := minorVersion(t, goModRequire(t, root, "go.mod", module))
		if got != wantK8s {
			t.Errorf("%s %s is incompatible with controller-runtime %s; want Kubernetes %s", module, got, cr, wantK8s)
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
