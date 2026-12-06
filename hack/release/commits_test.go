package release

import "testing"

func TestKind(t *testing.T) {
	cases := []struct {
		name   string
		author string
		msg    string
		want   string
	}{
		{"fix", "me", "fix: x", KindOther},
		{"chore", "me", "chore: x", KindOther},
		{"docs", "me", "docs: x", KindOther},
		{"refactor scope", "me", "refactor(core): x", KindOther},
		{"perf", "me", "perf: x", KindOther},
		{"ci", "me", "ci: x", KindOther},
		{"free form", "me", "update stuff", KindOther},
		{"free form with colon-less type", "me", "Bump x from 1 to 2", KindOther},
		{"feat", "me", "feat: x", KindFeature},
		{"feat upper", "me", "FEAT: x", KindFeature},
		{"feat scope", "me", "feat(api): x", KindFeature},
		{"feat bang", "me", "feat!: x", KindBreaking},
		{"fix scope bang", "me", "fix(api)!: x", KindBreaking},
		{"footer", "me", "fix: x\n\nBREAKING CHANGE: removes x", KindBreaking},
		{"footer hyphen", "me", "fix: x\n\nBREAKING-CHANGE: removes x", KindBreaking},
		{"footer after other text", "me", "feat: x\n\nbody text\n\nBREAKING CHANGE: y", KindBreaking},
		{"squash bullet is not parsed", "me", "fix: x\n\n* feat: add y\n* fix: z", KindOther},
		{"breaking mid-line", "me", "fix: x\n\nthis is not a BREAKING CHANGE: really", KindOther},
		{"footer text in subject only", "me", "BREAKING CHANGE: x", KindOther},
		{"dependabot", "dependabot[bot]", "chore(deps): bump x from 1 to 2", KindOther},
		{"dependabot with quoted footer", "dependabot[bot]",
			"chore(deps): bump x from 1 to 2\n\nRelease notes\nBREAKING CHANGE: upstream removed y", KindOther},
		{"dependabot bang", "dependabot[bot]", "chore(deps)!: bump x", KindOther},
		{"renovate", "renovate[bot]", "Update dependency x to v2", KindOther},
		{"deps scope human", "me", "build(deps): bump x\n\nBREAKING CHANGE: upstream", KindOther},
		{"deps-dev scope", "me", "chore(deps-dev): bump y", KindOther},
		{"deps scope feat", "me", "feat(deps): bump z", KindOther},
		{"deps is not a prefix match", "me", "feat(depsolver): x", KindFeature},
	}
	for _, tc := range cases {
		got := Kind(Commit{Author: tc.author, Message: tc.msg})
		if got != tc.want {
			t.Errorf("%s: Kind = %s, want %s", tc.name, got, tc.want)
		}
	}
}

func TestSkipped(t *testing.T) {
	for _, msg := range []string{
		"fix: x [skip release]",
		"fix: x [SKIP RELEASE]",
		"fix: x\n\nbody\n[Skip Release]",
		"Revert \"fix: x [skip release]\"",
	} {
		if !Skipped(msg) {
			t.Errorf("%q should be skipped", msg)
		}
	}
	for _, msg := range []string{"fix: x", "fix: skip release", "fix: [skip ci]", "fix: [skip  release]"} {
		if Skipped(msg) {
			t.Errorf("%q should not be skipped", msg)
		}
	}
}

func TestSubject(t *testing.T) {
	if got := Subject("feat: x\n\nbody"); got != "feat: x" {
		t.Fatalf("Subject = %q", got)
	}
	if got := Subject("only line"); got != "only line" {
		t.Fatalf("Subject = %q", got)
	}
}
