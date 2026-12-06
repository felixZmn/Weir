package release

import "testing"

func TestShipping(t *testing.T) {
	nonShipping := []string{
		"specs/012-versioned-release-pipeline/spec.md",
		".specify/memory/constitution.md",
		".cursor/skills/x/SKILL.md",
		".claude/settings.json",
		".opencode/agent.md",
		".github/workflows/delivery.yml",
		".github/dependabot.yml",
		"hack/release/publish.sh",
		"hack/ko-build.sh",
		"test/api/api_test.go",
		"tests/unit/x.py",
		"testdata/greader/sample.json",
		"README.md",
		"docs/guide.md",
		"charts/weir/README.md",
		"internal/store/store_test.go",
		"charts/weir/digest_test.go",
	}
	for _, path := range nonShipping {
		if Shipping(path) {
			t.Errorf("%s should not ship", path)
		}
	}
	shipping := []string{
		"internal/store/store.go",
		"cmd/main.go",
		"cmd/api/main.go",
		"Makefile",
		"go.mod",
		"go.sum",
		"charts/weir/Chart.yaml",
		"charts/weir/values.yaml",
		"charts/weir/templates/deployment.yaml",
		"web/package-lock.json",
		"web/src/App.tsx",
		".gitignore",
		".golangci.yml",
		"newdir/file.txt",
		// A prefix that only appears as a substring does not match.
		"mytest/x.go",
		"contest/y.go",
		"myspecs/a.txt",
		"internal/mdparse/readme.mdx",
	}
	for _, path := range shipping {
		if !Shipping(path) {
			t.Errorf("%s should ship", path)
		}
	}
}

func TestAnyShipping(t *testing.T) {
	if AnyShipping(nil) {
		t.Fatal("no paths cannot ship")
	}
	if AnyShipping([]string{"README.md", "specs/a.md"}) {
		t.Fatal("only non-shipping paths")
	}
	if !AnyShipping([]string{"README.md", "internal/x.go"}) {
		t.Fatal("one shipping path is enough")
	}
}
