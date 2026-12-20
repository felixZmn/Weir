// Package releasetest runs hack/release/publish.sh against a throwaway registry.
//
// The registry is crane's in-process registry. Only two things are replaced:
// cosign (it needs GitHub OIDC) and the ko build (so no daemon or module build
// is needed). The registry steps, tags, and chart packaging are the real ones.
package releasetest

import (
	"bytes"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	commitA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	commitB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	commitC = "cccccccccccccccccccccccccccccccccccccccc"
	commitD = "dddddddddddddddddddddddddddddddddddddddd"
	commitE = "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"
	commitF = "ffffffffffffffffffffffffffffffffffffffff"
)

type harness struct {
	t        *testing.T
	registry string // host:port/weir
	work     string
	ghDir    string
	script   string
	signed   string
	buildLog string
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	for _, tool := range []string{"crane", "helm", "jq", "git", "bash"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not on PATH", tool)
		}
	}
	work := t.TempDir()
	h := &harness{
		t:        t,
		work:     work,
		ghDir:    filepath.Join(work, "gh"),
		signed:   filepath.Join(work, "signed"),
		buildLog: filepath.Join(work, "builds"),
	}
	var err error
	if h.script, err = filepath.Abs("../publish.sh"); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(h.ghDir, 0o755); err != nil {
		t.Fatal(err)
	}
	h.writeFakeGH()

	addr := freeAddr(t)
	srv := exec.Command("crane", "registry", "serve", "--address", addr)
	var srvOut bytes.Buffer
	srv.Stdout, srv.Stderr = &srvOut, &srvOut
	srv.WaitDelay = 2 * time.Second
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = srv.Process.Kill()
		_ = srv.Wait()
	})
	deadline := time.Now().Add(10 * time.Second)
	for {
		conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("registry did not start: %s", srvOut.String())
		}
		time.Sleep(50 * time.Millisecond)
	}
	h.registry = addr + "/weir"
	return h
}

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	return l.Addr().String()
}

// writeFakeGH installs a gh that records "release create" and answers
// "release view" from what was created.
func (h *harness) writeFakeGH() {
	bin := filepath.Join(h.work, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		h.t.Fatal(err)
	}
	script := `#!/usr/bin/env bash
case "$1 $2" in
  "release view") [[ -e "$STUB_GH_DIR/created-$3" ]] ;;
  "release create")
    echo "$*" >>"$STUB_GH_DIR/log"
    : >"$STUB_GH_DIR/created-$3"
    ;;
  *) echo "fake gh: unsupported: $*" >&2; exit 2 ;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(script), 0o755); err != nil {
		h.t.Fatal(err)
	}
}

// helmEnv keeps Helm's cache and config inside the test's temp directory.
func (h *harness) helmEnv() []string {
	return []string{
		"HELM_CACHE_HOME=" + filepath.Join(h.work, "helm", "cache"),
		"HELM_CONFIG_HOME=" + filepath.Join(h.work, "helm", "config"),
		"HELM_DATA_HOME=" + filepath.Join(h.work, "helm", "data"),
	}
}

func (h *harness) env(sha string, extra ...string) []string {
	cosign, _ := filepath.Abs("cosign-stub.sh")
	build, _ := filepath.Abs("build-stub.sh")
	var env []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "GITHUB_") || strings.HasPrefix(kv, "STUB_") {
			continue // GITHUB_ACTIONS must stay unset so the test seams are honored
		}
		env = append(env, kv)
	}
	env = append(env,
		"PATH="+filepath.Join(h.work, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GITHUB_SHA="+sha,
		"GITHUB_REPOSITORY=felixZmn/Weir",
		"REGISTRY="+h.registry,
		"COSIGN="+cosign,
		"WEIR_RELEASE_BUILD="+build,
		"STUB_SIGNED_FILE="+h.signed,
		"STUB_BUILD_LOG="+h.buildLog,
		"STUB_GH_DIR="+h.ghDir,
		"STUB_BUILD_SALT=salt-"+sha[:1],
	)
	env = append(env, h.helmEnv()...)
	return append(env, extra...)
}

func (h *harness) decisionFile() string {
	path := filepath.Join(h.work, "decision.json")
	body := `{"action":"release","commits":[{"sha":"abc1234","subject":"fix: something","kind":"other"}]}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		h.t.Fatal(err)
	}
	return path
}

func (h *harness) publish(version, sha string, extra ...string) (string, error) {
	h.t.Helper()
	cmd := exec.Command("bash", h.script, version, h.decisionFile())
	cmd.Env = h.env(sha, extra...)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	return out.String(), err
}

func (h *harness) mustPublish(version, sha string, extra ...string) string {
	h.t.Helper()
	out, err := h.publish(version, sha, extra...)
	if err != nil {
		h.t.Fatalf("publish %s at %s: %v\n%s", version, sha[:7], err, out)
	}
	return out
}

func (h *harness) mustFail(version, sha string, extra ...string) string {
	h.t.Helper()
	out, err := h.publish(version, sha, extra...)
	if err == nil {
		h.t.Fatalf("publish %s at %s should have failed\n%s", version, sha[:7], out)
	}
	return out
}

// digest returns the digest of ref, or "" when it is absent.
func (h *harness) digest(ref string) string {
	h.t.Helper()
	out, err := exec.Command("crane", "digest", "--insecure", ref).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func (h *harness) ref(name, tag string) string { return h.registry + "/" + name + ":" + tag }

func (h *harness) lines(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return strings.Fields(string(data))
}

func (h *harness) releaseCalls() []string {
	data, err := os.ReadFile(filepath.Join(h.ghDir, "log"))
	if err != nil {
		return nil
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func (h *harness) chartRevision(version string) string {
	h.t.Helper()
	cmd := exec.Command("helm", "show", "chart", "oci://"+h.registry+"/charts/weir",
		"--version", version, "--plain-http")
	cmd.Env = append(os.Environ(), h.helmEnv()...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		h.t.Fatalf("helm show chart: %v\n%s", err, out)
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "org.opencontainers.image.revision:") {
			return strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "org.opencontainers.image.revision:")), `"`)
		}
	}
	return ""
}

func (h *harness) chartVersion(version string) (chartVersion, appVersion string) {
	h.t.Helper()
	cmd := exec.Command("helm", "show", "chart", "oci://"+h.registry+"/charts/weir",
		"--version", version, "--plain-http")
	cmd.Env = append(os.Environ(), h.helmEnv()...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		h.t.Fatalf("helm show chart: %v\n%s", err, out)
	}
	for _, line := range strings.Split(string(out), "\n") {
		switch {
		case strings.HasPrefix(line, "version:"):
			chartVersion = strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "version:")), `"`)
		case strings.HasPrefix(line, "appVersion:"):
			appVersion = strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "appVersion:")), `"`)
		}
	}
	return chartVersion, appVersion
}

func readTracked(t *testing.T) map[string]string {
	t.Helper()
	files := map[string]string{}
	for _, f := range []string{"charts/weir/Chart.yaml", "charts/weir/values.yaml"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "..", f))
		if err != nil {
			t.Fatal(err)
		}
		files[f] = string(data)
	}
	return files
}

func TestPublishFirstRelease(t *testing.T) {
	h := newHarness(t)
	before := readTracked(t)

	out := h.mustPublish("1.0.0", commitA)

	short := "sha-" + commitA[:12]
	for _, name := range []string{"operator", "api"} {
		ver := h.digest(h.ref(name, "1.0.0"))
		sha := h.digest(h.ref(name, short))
		if ver == "" || ver != sha {
			t.Fatalf("%s: 1.0.0 = %q, %s = %q; want the same digest\n%s", name, ver, short, sha, out)
		}
	}
	if h.digest(h.ref("operator", "1.0.0")) == h.digest(h.ref("api", "1.0.0")) {
		t.Fatal("operator and api share a digest; the stub should differ by name")
	}
	if h.digest(h.ref("charts/weir", "1.0.0")) == "" {
		t.Fatalf("chart 1.0.0 missing\n%s", out)
	}
	if v, app := h.chartVersion("1.0.0"); v != "1.0.0" || app != "1.0.0" {
		t.Fatalf("chart version %q appVersion %q, want 1.0.0 for both", v, app)
	}
	if rev := h.chartRevision("1.0.0"); rev != commitA {
		t.Fatalf("chart revision %q, want %q", rev, commitA)
	}

	signed := h.lines(h.signed)
	if len(signed) != 3 {
		t.Fatalf("signed refs %v, want operator, api, and chart", signed)
	}
	calls := h.releaseCalls()
	if len(calls) != 1 || !strings.Contains(calls[0], "release create v1.0.0") ||
		!strings.Contains(calls[0], "--target "+commitA) {
		t.Fatalf("release calls: %v", calls)
	}
	if !strings.Contains(out, "released 1.0.0") {
		t.Fatalf("missing completion line:\n%s", out)
	}

	after := readTracked(t)
	for f, want := range before {
		if after[f] != want {
			t.Fatalf("%s was modified by the release", f)
		}
	}
}

func TestPublishRerunSkipsIdentical(t *testing.T) {
	h := newHarness(t)
	h.mustPublish("1.0.0", commitA)
	op := h.digest(h.ref("operator", "1.0.0"))
	api := h.digest(h.ref("api", "1.0.0"))
	chart := h.digest(h.ref("charts/weir", "1.0.0"))
	builds := len(h.lines(h.buildLog))

	out := h.mustPublish("1.0.0", commitA)

	if h.digest(h.ref("operator", "1.0.0")) != op || h.digest(h.ref("api", "1.0.0")) != api ||
		h.digest(h.ref("charts/weir", "1.0.0")) != chart {
		t.Fatal("a rerun changed a published artifact")
	}
	if got := len(h.lines(h.buildLog)); got != builds {
		t.Fatalf("a rerun built %d more images", got-builds)
	}
	if got := len(h.releaseCalls()); got != 1 {
		t.Fatalf("release create ran %d times, want 1", got)
	}
	for _, want := range []string{"identical, skipped", "already exists, skipped"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}
}

func TestPublishDifferentCommitSameVersionFails(t *testing.T) {
	h := newHarness(t)
	h.mustPublish("1.0.0", commitA)
	op := h.digest(h.ref("operator", "1.0.0"))
	api := h.digest(h.ref("api", "1.0.0"))
	chart := h.digest(h.ref("charts/weir", "1.0.0"))
	signed := len(h.lines(h.signed))
	builds := len(h.lines(h.buildLog))

	out := h.mustFail("1.0.0", commitB)

	if !strings.Contains(out, "refusing to overwrite") || !strings.Contains(out, "operator:1.0.0") {
		t.Fatalf("failure does not name the artifact:\n%s", out)
	}
	if h.digest(h.ref("operator", "1.0.0")) != op || h.digest(h.ref("api", "1.0.0")) != api ||
		h.digest(h.ref("charts/weir", "1.0.0")) != chart {
		t.Fatal("a conflicting run changed a published artifact")
	}
	if h.digest(h.ref("operator", "sha-"+commitB[:12])) != "" {
		t.Fatal("a conflicting run pushed a sha tag")
	}
	if got := len(h.lines(h.signed)); got != signed {
		t.Fatal("a conflicting run signed something")
	}
	if got := len(h.lines(h.buildLog)); got != builds {
		t.Fatal("a conflicting run built an image")
	}
	if got := len(h.releaseCalls()); got != 1 {
		t.Fatalf("a conflicting run created a release: %v", h.releaseCalls())
	}
}

func TestPublishResumesFromShaTags(t *testing.T) {
	h := newHarness(t)
	// Simulate a run that stopped after pushing the sha tags: push them by hand
	// with the same build stub, then run the release.
	for _, name := range []string{"operator", "api"} {
		out, err := exec.Command("bash", "-c",
			fmt.Sprintf(`tar="$(STUB_BUILD_SALT=salt-c %s %s)" && crane push --insecure "$tar" %s`,
				mustAbs(t, "build-stub.sh"), name, h.ref(name, "sha-"+commitC[:12]))).CombinedOutput()
		if err != nil {
			t.Fatalf("seed %s: %v\n%s", name, err, out)
		}
	}
	seeded := h.digest(h.ref("operator", "sha-"+commitC[:12]))
	builds := len(h.lines(h.buildLog))

	out := h.mustPublish("1.1.0", commitC, "STUB_BUILD_LOG="+h.buildLog)

	if got := h.digest(h.ref("operator", "1.1.0")); got != seeded {
		t.Fatalf("1.1.0 = %q, want the seeded digest %q\n%s", got, seeded, out)
	}
	if got := len(h.lines(h.buildLog)); got != builds {
		t.Fatalf("resume rebuilt %d images", got-builds)
	}
	if !strings.Contains(out, "not rebuilding") {
		t.Fatalf("output missing the resume line:\n%s", out)
	}
	if len(h.releaseCalls()) != 1 {
		t.Fatalf("release calls: %v", h.releaseCalls())
	}
}

func TestPublishResumesAfterChartSigningFailure(t *testing.T) {
	h := newHarness(t)
	flag := filepath.Join(h.work, "fail-once")
	extra := []string{"STUB_FAIL_SIGN_MATCH=charts/weir", "STUB_FAIL_SIGN_FLAG=" + flag}

	out := h.mustFail("1.2.0", commitD, extra...)
	if !strings.Contains(out, "signing failed for") || !strings.Contains(out, "charts/weir") {
		t.Fatalf("failure does not name the chart:\n%s", out)
	}
	if h.digest(h.ref("charts/weir", "1.2.0")) == "" {
		t.Fatal("the chart should already be pushed")
	}
	if len(h.releaseCalls()) != 0 {
		t.Fatalf("a release was created before every artifact was signed: %v", h.releaseCalls())
	}
	chart := h.digest(h.ref("charts/weir", "1.2.0"))
	builds := len(h.lines(h.buildLog))

	h.mustPublish("1.2.0", commitD, extra...)

	if h.digest(h.ref("charts/weir", "1.2.0")) != chart {
		t.Fatal("the rerun changed the chart")
	}
	if got := len(h.lines(h.buildLog)); got != builds {
		t.Fatalf("the rerun rebuilt %d images", got-builds)
	}
	chartRef := h.registry + "/charts/weir@" + chart
	found := false
	for _, ref := range h.lines(h.signed) {
		if ref == chartRef {
			found = true
		}
	}
	if !found {
		t.Fatalf("chart %s was not signed on the rerun: %v", chartRef, h.lines(h.signed))
	}
	if len(h.releaseCalls()) != 1 {
		t.Fatalf("release calls: %v", h.releaseCalls())
	}
}

func TestPublishChartConflictFails(t *testing.T) {
	h := newHarness(t)
	h.mustPublish("1.3.0", commitE)
	chart := h.digest(h.ref("charts/weir", "1.3.0"))

	// Make the images look identical for commit F so only the chart conflicts.
	for _, name := range []string{"operator", "api"} {
		digest := h.digest(h.ref(name, "1.3.0"))
		out, err := exec.Command("crane", "tag", "--insecure",
			h.registry+"/"+name+"@"+digest, "sha-"+commitF[:12]).CombinedOutput()
		if err != nil {
			t.Fatalf("seed sha tag: %v\n%s", err, out)
		}
	}

	out := h.mustFail("1.3.0", commitF)

	if !strings.Contains(out, "charts/weir:1.3.0") || !strings.Contains(out, "refusing to overwrite") {
		t.Fatalf("failure does not name the chart:\n%s", out)
	}
	if h.digest(h.ref("charts/weir", "1.3.0")) != chart {
		t.Fatal("the conflicting run changed the chart")
	}
	if len(h.releaseCalls()) != 1 {
		t.Fatalf("a conflicting run created a release: %v", h.releaseCalls())
	}
}

func TestPublishRejectsBadInput(t *testing.T) {
	h := newHarness(t)
	for _, version := range []string{"v1.0.0", "1.0", "01.0.0", "1.0.0-rc1", ""} {
		out, err := h.publish(version, commitA)
		if err == nil {
			t.Fatalf("version %q accepted:\n%s", version, out)
		}
	}
	if h.digest(h.ref("operator", "1.0.0")) != "" {
		t.Fatal("a rejected run pushed an image")
	}
}

func mustAbs(t *testing.T, path string) string {
	t.Helper()
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	return abs
}
