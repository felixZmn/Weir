package release

import (
	"fmt"
	"strings"
)

// Input is the push and the digests already known.
type Input struct {
	Paths            []string
	HasRelease       bool
	ChartChanged     bool
	PreviousOperator string
	PreviousAPI      string
	OperatorDigest   string
	APIDigest        string
}

// Plan says which images to build and which artifacts to publish.
type Plan struct {
	BuildOperator   bool
	BuildAPI        bool
	PublishOperator bool
	PublishAPI      bool
	PublishChart    bool
}

// Decide classifies paths and compares digests. It does not run a build.
func Decide(in Input) (Plan, error) {
	var operator, api, chart bool
	for _, path := range in.Paths {
		op, ap, ch, ignored, known := classify(path)
		if !known {
			return Plan{}, fmt.Errorf("unclassified path %s", path)
		}
		if ignored {
			continue
		}
		operator = operator || op
		api = api || ap
		chart = chart || ch
	}
	chart = chart || in.ChartChanged
	if !operator && !api && !chart {
		return Plan{}, nil
	}
	if !in.HasRelease {
		return Plan{
			BuildOperator:   true,
			BuildAPI:        true,
			PublishOperator: true,
			PublishAPI:      true,
			PublishChart:    true,
		}, nil
	}
	plan := Plan{BuildOperator: operator, BuildAPI: api}
	if operator && in.OperatorDigest != "" && in.OperatorDigest != in.PreviousOperator {
		plan.PublishOperator = true
	}
	if api && in.APIDigest != "" && in.APIDigest != in.PreviousAPI {
		plan.PublishAPI = true
	}
	plan.PublishChart = chart || plan.PublishOperator || plan.PublishAPI
	return plan, nil
}

func classify(path string) (operator, api, chart, ignored, known bool) {
	for _, rule := range operatorRules {
		if matchPath(path, rule) {
			operator = true
			known = true
		}
	}
	for _, rule := range apiRules {
		if matchPath(path, rule) {
			api = true
			known = true
		}
	}
	if matchPath(path, "charts/weir/") {
		chart = true
		known = true
	}
	if operator || api || chart {
		return operator, api, chart, false, true
	}
	if isIgnored(path) {
		return false, false, false, true, true
	}
	return false, false, false, false, false
}

var operatorRules = []string{
	"cmd/main.go",
	"api/",
	"internal/controller/",
	"internal/fetch/",
	"internal/icon/",
	"internal/metrics/",
	"internal/parse/",
	"internal/retire/",
	"internal/sanitize/",
	"internal/schedule/",
	"internal/store/",
	"internal/urlhash/",
	"go.mod",
	"go.sum",
	"Makefile",
	"hack/ko-build.sh",
}

var apiRules = []string{
	"cmd/api/",
	"internal/api/",
	"internal/opml/",
	"internal/secrethash/",
	"internal/store/",
	"web/",
	"go.mod",
	"go.sum",
	"Makefile",
	"hack/ko-build.sh",
}

func matchPath(path, rule string) bool {
	if strings.HasSuffix(rule, "/") {
		base := strings.TrimSuffix(rule, "/")
		return path == base || strings.HasPrefix(path, rule)
	}
	return path == rule
}

func isIgnored(path string) bool {
	for _, prefix := range []string{"specs/", ".specify/", ".opencode/", ".github/", "hack/release/", "test/", "db/"} {
		base := strings.TrimSuffix(prefix, "/")
		if path == base || strings.HasPrefix(path, prefix) {
			return true
		}
	}
	if path == "README.md" {
		return true
	}
	return !strings.Contains(path, "/") && strings.HasSuffix(path, ".md")
}
