package release

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type repo struct {
	t   *testing.T
	dir string
}

func newRepo(t *testing.T) *repo {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	r := &repo{t: t, dir: t.TempDir()}
	r.git("init", "-q", "-b", "main")
	r.git("config", "user.email", "maintainer@example.com")
	r.git("config", "user.name", "maintainer")
	r.git("config", "commit.gpgsign", "false")
	r.git("config", "tag.gpgsign", "false")
	return r
}

func (r *repo) git(args ...string) string {
	r.t.Helper()
	cmd := exec.Command("git", append([]string{"-C", r.dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// commit writes each path and commits with message.
func (r *repo) commit(message string, paths ...string) string {
	r.t.Helper()
	for _, p := range paths {
		full := filepath.Join(r.dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			r.t.Fatal(err)
		}
		prev, _ := os.ReadFile(full)
		if err := os.WriteFile(full, append(prev, []byte(message+"\n")...), 0o644); err != nil {
			r.t.Fatal(err)
		}
		r.git("add", p)
	}
	r.git("commit", "-q", "--allow-empty", "-m", message)
	return r.git("rev-parse", "HEAD")
}

func (r *repo) plan(sha, force string) Decision {
	r.t.Helper()
	d, err := Plan(r.dir, sha, force)
	if err != nil {
		r.t.Fatalf("Plan: %v", err)
	}
	return d
}

func TestReleaseTagsFilter(t *testing.T) {
	got := ReleaseTags([]string{"v1.2.3", "v1.10.0", "v1.2.3-rc1", "foo", "1.2.3", "v1.9.9", "v01.2.3", "v1.2"})
	want := []string{"v1.2.3", "v1.9.9", "v1.10.0"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestLastReleaseHighestNotNearest(t *testing.T) {
	r := newRepo(t)
	r.commit("fix: one", "internal/a.go")
	r.git("tag", "v1.5.0")
	r.commit("fix: two", "internal/a.go")
	r.git("tag", "v1.2.0") // nearer, but lower
	r.git("tag", "v1.9.0-rc1")
	r.git("tag", "hand-made")
	head := r.commit("fix: three", "internal/a.go")
	got, err := LastRelease(r.dir, head)
	if err != nil || got != "v1.5.0" {
		t.Fatalf("LastRelease = %q, %v", got, err)
	}
}

func TestLastReleaseNone(t *testing.T) {
	r := newRepo(t)
	head := r.commit("feat: first", "internal/a.go")
	r.git("tag", "v2.0.0-rc1")
	got, err := LastRelease(r.dir, head)
	if err != nil || got != "" {
		t.Fatalf("LastRelease = %q, %v", got, err)
	}
}

func TestHeadTagAndCovered(t *testing.T) {
	r := newRepo(t)
	first := r.commit("fix: one", "internal/a.go")
	second := r.commit("fix: two", "internal/a.go")
	r.git("tag", "v1.0.1", second)

	if tag, _ := HeadTag(r.dir, second); tag != "v1.0.1" {
		t.Fatalf("HeadTag second = %q", tag)
	}
	if tag, _ := HeadTag(r.dir, first); tag != "" {
		t.Fatalf("HeadTag first = %q", tag)
	}
	if c, _ := Covered(r.dir, second); c {
		t.Fatal("the tagged commit itself is not covered")
	}
	if c, _ := Covered(r.dir, first); !c {
		t.Fatal("a commit inside a newer tag is covered")
	}
	third := r.commit("fix: three", "internal/a.go")
	if c, _ := Covered(r.dir, third); c {
		t.Fatal("a commit after the tag is not covered")
	}
	r.git("tag", "v1.0.2-rc1", third)
	if c, _ := Covered(r.dir, third); c {
		t.Fatal("pre-release tags do not cover")
	}
}

func TestCommitsSince(t *testing.T) {
	r := newRepo(t)
	root := r.commit("chore: root", "README.md", "internal/a.go")
	if commits, err := CommitsSince(r.dir, "", root); err != nil || len(commits) != 1 {
		t.Fatalf("root commit: %v %v", commits, err)
	} else if !reflect.DeepEqual(commits[0].Paths, []string{"README.md", "internal/a.go"}) {
		t.Fatalf("root paths: %v", commits[0].Paths)
	}
	r.git("tag", "v0.1.0")

	r.git("switch", "-q", "-c", "topic")
	r.commit("feat: on topic", "internal/b.go")
	r.git("switch", "-q", "main")
	r.commit("fix: on main", "internal/c.go")
	r.git("merge", "-q", "--no-ff", "-m", "merge topic", "topic")
	r.git("mv", "internal/c.go", "internal/d.go")
	r.git("rm", "-q", "internal/a.go")
	r.git("commit", "-q", "-m", "refactor: rename and delete")
	head := r.git("rev-parse", "HEAD")

	commits, err := CommitsSince(r.dir, "v0.1.0", head)
	if err != nil {
		t.Fatal(err)
	}
	var subjects []string
	for _, c := range commits {
		subjects = append(subjects, Subject(c.Message))
		if c.Author != "maintainer" {
			t.Fatalf("author %q", c.Author)
		}
	}
	want := []string{"feat: on topic", "fix: on main", "refactor: rename and delete"}
	sortStrings := func(s []string) []string { c := append([]string{}, s...); sortInPlace(c); return c }
	if !reflect.DeepEqual(sortStrings(subjects), sortStrings(want)) {
		t.Fatalf("subjects %v, want %v (merge commit must be excluded)", subjects, want)
	}
	last := commits[len(commits)-1]
	if !reflect.DeepEqual(sortStrings(last.Paths), []string{"internal/a.go", "internal/c.go", "internal/d.go"}) {
		t.Fatalf("rename and delete paths: %v", last.Paths)
	}
}

func sortInPlace(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

func TestPlanDocsOnlyAndSkip(t *testing.T) {
	r := newRepo(t)
	r.commit("fix: base", "internal/a.go")
	r.git("tag", "v1.4.2")
	docs := r.commit("docs: readme", "README.md")
	if d := r.plan(docs, ""); d.Action != ActionNone {
		t.Fatalf("docs-only: %+v", d)
	}
	skipped := r.commit("[skip release] fix: x", "internal/x.go")
	if d := r.plan(skipped, ""); d.Action != ActionNone {
		t.Fatalf("skipped shipping commit: %+v", d)
	}
}

func TestPlanCommitForms(t *testing.T) {
	cases := []struct {
		name string
		msg  string
		want string
	}{
		{"fix", "fix: x", "1.4.3"},
		{"feat", "feat: x", "1.5.0"},
		{"bang", "feat!: x", "2.0.0"},
		{"footer", "fix: x\n\nBREAKING CHANGE: removes y", "2.0.0"},
		{"free form", "tweak the thing", "1.4.3"},
	}
	for _, tc := range cases {
		r := newRepo(t)
		r.commit("fix: base", "internal/a.go")
		r.git("tag", "v1.4.2")
		head := r.commit(tc.msg, "internal/x.go")
		d := r.plan(head, "")
		if d.Action != ActionRelease || d.Version != tc.want {
			t.Errorf("%s: %+v, want %s", tc.name, d, tc.want)
		}
	}
}

func TestPlanFirstReleaseAndPrereleaseTag(t *testing.T) {
	r := newRepo(t)
	r.commit("fix: base", "internal/a.go")
	r.git("tag", "v9.9.9-rc1")
	head := r.commit("feat: first", "internal/x.go")
	d := r.plan(head, "")
	if d.Action != ActionRelease || d.Version != "0.1.0" {
		t.Fatalf("no release tag, pre-release ignored: %+v", d)
	}
	if len(d.Commits) != 2 {
		t.Fatalf("all commits count when there is no tag: %+v", d.Commits)
	}
}

func TestPlanForcedAndReuse(t *testing.T) {
	r := newRepo(t)
	r.commit("fix: base", "internal/a.go")
	r.git("tag", "v1.4.2")
	docs := r.commit("docs: readme", "README.md")

	if d := r.plan(docs, ""); d.Action != ActionNone {
		t.Fatalf("auto: %+v", d)
	}
	if d := r.plan(docs, "minor"); d.Action != ActionRelease || d.Version != "1.5.0" || !d.Forced {
		t.Fatalf("forced minor: %+v", d)
	}
	r.git("tag", "v1.4.3", docs)
	if d := r.plan(docs, "patch"); d.Action != ActionReuse || d.Version != "1.4.3" {
		t.Fatalf("forced on tagged commit: %+v", d)
	}
	if _, err := Plan(r.dir, docs, "huge"); err == nil {
		t.Fatal("invalid force accepted")
	}

	empty := newRepo(t)
	only := empty.commit("docs: x", "README.md")
	if d := empty.plan(only, "major"); d.Version != "1.0.0" {
		t.Fatalf("forced major with no tags: %+v", d)
	}
}

func TestPlanCoveredByNewerTag(t *testing.T) {
	r := newRepo(t)
	r.commit("fix: base", "internal/a.go")
	r.git("tag", "v1.4.2")
	older := r.commit("fix: older", "internal/a.go")
	r.commit("fix: newer", "internal/a.go")
	r.git("tag", "v1.4.3")
	if d := r.plan(older, ""); d.Action != ActionNone {
		t.Fatalf("covered: %+v", d)
	}
}

func TestPlanError(t *testing.T) {
	if _, err := Plan(t.TempDir(), "deadbeef", ""); err == nil {
		t.Fatal("not a repository must be an error")
	}
}
