package release

import (
	"regexp"
	"strings"
)

// Commit kinds, lowest to highest.
const (
	KindOther    = "other"
	KindFeature  = "feature"
	KindBreaking = "breaking"
)

const skipMarker = "[skip release]"

var headerPattern = regexp.MustCompile(`^([A-Za-z]+)(?:\(([^)]*)\))?(!)?: .+`)

var footerPattern = regexp.MustCompile(`^BREAKING[ -]CHANGE: `)

var dependencyBots = map[string]bool{
	"dependabot[bot]": true,
	"renovate[bot]":   true,
}

// Skipped reports whether the commit message carries the skip marker.
func Skipped(message string) bool {
	return strings.Contains(strings.ToLower(message), skipMarker)
}

// Subject is the first line of a commit message.
func Subject(message string) string {
	line, _, _ := strings.Cut(message, "\n")
	return strings.TrimSpace(line)
}

// Kind classifies a commit for the bump: breaking, feature, or other.
// A dependency-bot commit is always other, so text quoted from upstream
// release notes cannot raise the bump.
func Kind(c Commit) string {
	subject := Subject(c.Message)
	match := headerPattern.FindStringSubmatch(subject)
	if dependencyBots[c.Author] {
		return KindOther
	}
	if match != nil {
		scope := strings.ToLower(match[2])
		if scope == "deps" || scope == "deps-dev" {
			return KindOther
		}
	}
	if match != nil && match[3] == "!" {
		return KindBreaking
	}
	_, body, _ := strings.Cut(c.Message, "\n")
	for _, line := range strings.Split(body, "\n") {
		if footerPattern.MatchString(line) {
			return KindBreaking
		}
	}
	if match != nil && strings.EqualFold(match[1], "feat") {
		return KindFeature
	}
	return KindOther
}
