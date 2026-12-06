package release

import "strings"

// nonShippingDirs are directory prefixes whose files never reach an image or
// the chart. Everything else ships, including paths nobody has classified.
var nonShippingDirs = []string{
	"specs/",
	".specify/",
	".cursor/",
	".claude/",
	".opencode/",
	".github/",
	"hack/",
	"test/",
	"tests/",
	"testdata/",
}

// Shipping reports whether a change to path makes a release necessary.
// path uses "/" and is relative to the repository root.
func Shipping(path string) bool {
	for _, dir := range nonShippingDirs {
		if strings.HasPrefix(path, dir) {
			return false
		}
	}
	if strings.HasSuffix(path, ".md") || strings.HasSuffix(path, "_test.go") {
		return false
	}
	return true
}

// AnyShipping reports whether at least one path ships.
func AnyShipping(paths []string) bool {
	for _, path := range paths {
		if Shipping(path) {
			return true
		}
	}
	return false
}
