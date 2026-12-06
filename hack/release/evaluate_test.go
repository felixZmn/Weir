package release

import (
	"strings"
	"testing"
)

func commit(sha, msg string, paths ...string) Commit {
	return Commit{SHA: sha + "0000000", Author: "maintainer", Message: msg, Paths: paths}
}

func bot(sha, msg string, paths ...string) Commit {
	c := commit(sha, msg, paths...)
	c.Author = "dependabot[bot]"
	return c
}

func mustEvaluate(t *testing.T, in Input) Decision {
	t.Helper()
	d, err := Evaluate(in)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	return d
}

func TestEvaluateReuseAndCovered(t *testing.T) {
	d := mustEvaluate(t, Input{Last: "1.4.2", Head: "1.4.3", Force: "major"})
	if d.Action != ActionReuse || d.Version != "1.4.3" {
		t.Fatalf("reuse ignores Force: %+v", d)
	}
	d = mustEvaluate(t, Input{Last: "1.4.2", Covered: true,
		Commits: []Commit{commit("a", "fix: x", "internal/x.go")}})
	if d.Action != ActionNone || d.Version != "" {
		t.Fatalf("covered gives none: %+v", d)
	}
	if _, err := Evaluate(Input{Head: "1.4"}); err == nil {
		t.Fatal("malformed head version accepted")
	}
}

func TestEvaluateForced(t *testing.T) {
	cases := []struct{ last, force, want string }{
		{"1.4.2", "patch", "1.4.3"},
		{"1.4.2", "minor", "1.5.0"},
		{"1.4.2", "major", "2.0.0"},
		{"", "minor", "0.1.0"},
		{"", "major", "1.0.0"},
		{"", "patch", "0.0.1"},
	}
	for _, tc := range cases {
		d := mustEvaluate(t, Input{Last: tc.last, Force: tc.force,
			Commits: []Commit{commit("a", "docs: x", "README.md")}})
		if d.Action != ActionRelease || d.Version != tc.want || !d.Forced || d.Bump != tc.force {
			t.Errorf("last %q force %s: %+v, want version %s", tc.last, tc.force, d, tc.want)
		}
	}
	if _, err := Evaluate(Input{Last: "1.0.0", Force: "huge"}); err == nil {
		t.Fatal("unknown force level accepted")
	}
}

func TestEvaluateQuiet(t *testing.T) {
	d := mustEvaluate(t, Input{Last: "1.4.2", Commits: []Commit{
		commit("a", "docs: x", "README.md"),
		commit("b", "feat: spec", "specs/x/spec.md", ".specify/y"),
		commit("c", "ci: x", ".github/workflows/delivery.yml"),
		commit("d", "test: x", "internal/store/store_test.go", "test/api/x.go"),
	}})
	if d.Action != ActionNone || d.Version != "" || len(d.Commits) != 0 {
		t.Fatalf("non-shipping only: %+v", d)
	}
	if !strings.Contains(d.Reason, "4 counted") || !strings.Contains(d.Reason, "none touch a shipping path") {
		t.Fatalf("reason: %q", d.Reason)
	}
	d = mustEvaluate(t, Input{Last: "1.4.2"})
	if d.Action != ActionNone {
		t.Fatalf("no commits: %+v", d)
	}
}

func TestEvaluateMixedPathsReleases(t *testing.T) {
	d := mustEvaluate(t, Input{Last: "1.4.2", Commits: []Commit{
		commit("a", "docs: x", "README.md", "internal/x.go"),
	}})
	if d.Action != ActionRelease || d.Version != "1.4.3" {
		t.Fatalf("%+v", d)
	}
}

func TestEvaluateSkipRelease(t *testing.T) {
	d := mustEvaluate(t, Input{Last: "1.4.2", Commits: []Commit{
		commit("a", "fix: x [SKIP RELEASE]", "internal/x.go"),
	}})
	if d.Action != ActionNone {
		t.Fatalf("skipped shipping commit: %+v", d)
	}
	d = mustEvaluate(t, Input{Last: "1.4.2", Commits: []Commit{
		commit("a", "fix: x [skip release]", "internal/x.go"),
		commit("b", "docs: y", "README.md"),
	}})
	if d.Action != ActionNone || len(d.Commits) != 0 {
		t.Fatalf("skipped plus docs: %+v", d)
	}
	d = mustEvaluate(t, Input{Last: "1.4.2", Commits: []Commit{
		commit("a", "feat!: big [skip release]", "internal/x.go"),
		commit("b", "fix: y", "internal/y.go"),
	}})
	if d.Action != ActionRelease || d.Version != "1.4.3" {
		t.Fatalf("skipped breaking must not raise the bump: %+v", d)
	}
	if len(d.Commits) != 1 || d.Commits[0].Subject != "fix: y" || d.Commits[0].SHA != "b000000" {
		t.Fatalf("only the counted commit is listed: %+v", d.Commits)
	}
}

func TestEvaluateTypeNeverSkips(t *testing.T) {
	for _, msg := range []string{"docs: x", "chore: x", "ci: x", "test: x", "style: x", "refactor: x", "random words"} {
		d := mustEvaluate(t, Input{Last: "1.4.2", Commits: []Commit{commit("a", msg, "internal/x.go")}})
		if d.Action != ActionRelease || d.Version != "1.4.3" {
			t.Errorf("%q: %+v", msg, d)
		}
	}
}

func TestEvaluateBump(t *testing.T) {
	ship := "internal/x.go"
	cases := []struct {
		name    string
		last    string
		commits []Commit
		want    string
	}{
		{"patch only", "1.4.2", []Commit{commit("a", "fix: a", ship), commit("b", "chore: b", ship)}, "1.4.3"},
		{"feature", "1.4.2", []Commit{commit("a", "fix: a", ship), commit("b", "feat: b", ship)}, "1.5.0"},
		{"bang", "1.4.2", []Commit{commit("a", "feat!: a", ship), commit("b", "fix: b", ship)}, "2.0.0"},
		{"footer", "1.4.2", []Commit{commit("a", "fix: a\n\nBREAKING CHANGE: x", ship)}, "2.0.0"},
		{"free form", "1.4.2", []Commit{commit("a", "tweak things", ship)}, "1.4.3"},
		{"highest wins", "1.4.2", []Commit{
			commit("a", "feat: a", ship), commit("b", "fix!: b", ship), commit("c", "fix: c", ship)}, "2.0.0"},
		{"first release fix", "", []Commit{commit("a", "fix: a", ship)}, "0.0.1"},
		{"first release feat", "", []Commit{commit("a", "feat: a", ship)}, "0.1.0"},
		{"first release breaking", "", []Commit{commit("a", "feat!: a", ship)}, "1.0.0"},
		{"breaking at major zero", "0.1.1", []Commit{commit("a", "feat!: a", ship)}, "1.0.0"},
		{"docs-only feat counts toward the bump", "1.4.2", []Commit{
			commit("a", "feat: docs site", "README.md"), commit("b", "fix: y", ship)}, "1.5.0"},
	}
	for _, tc := range cases {
		d := mustEvaluate(t, Input{Last: tc.last, Commits: tc.commits})
		if d.Action != ActionRelease || d.Version != tc.want {
			t.Errorf("%s: %+v, want %s", tc.name, d, tc.want)
		}
	}
}

func TestEvaluateDependencyUpdates(t *testing.T) {
	cases := []struct {
		name string
		c    Commit
		want string
	}{
		{"go modules with quoted footer",
			bot("a", "chore(deps): bump x from 1.9.0 to 2.0.0\n\nBREAKING CHANGE: upstream", "go.mod", "go.sum"), "1.4.3"},
		{"npm lockfile",
			bot("a", "chore(deps): bump y", "web/package.json", "web/package-lock.json"), "1.4.3"},
		{"dev dependency",
			bot("a", "chore(deps-dev): bump jsdom from 27.2.0 to 31.0.1 in /web", "web/package-lock.json"), "1.4.3"},
		{"chart dependency", bot("a", "chore(deps): bump chart", "charts/weir/Chart.yaml"), "1.4.3"},
		{"free form renovate",
			Commit{SHA: "a0000000", Author: "renovate[bot]", Message: "Bump x", Paths: []string{"go.sum"}}, "1.4.3"},
		{"ci only", bot("a", "build(deps): bump actions/checkout", ".github/workflows/delivery.yml"), ""},
	}
	for _, tc := range cases {
		d := mustEvaluate(t, Input{Last: "1.4.2", Commits: []Commit{tc.c}})
		if tc.want == "" {
			if d.Action != ActionNone {
				t.Errorf("%s: %+v", tc.name, d)
			}
			continue
		}
		if d.Action != ActionRelease || d.Version != tc.want || d.Bump != "patch" {
			t.Errorf("%s: %+v, want %s", tc.name, d, tc.want)
		}
	}
}

func TestDecisionCommitsNeverNil(t *testing.T) {
	for _, in := range []Input{
		{Head: "1.0.0"},
		{Covered: true},
		{Last: "1.0.0"},
	} {
		if d := mustEvaluate(t, in); d.Commits == nil {
			t.Errorf("%+v: commits must encode as [] not null", in)
		}
	}
}
