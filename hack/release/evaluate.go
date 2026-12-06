package release

import "fmt"

// Actions in a Decision.
const (
	ActionRelease = "release"
	ActionNone    = "none"
	ActionReuse   = "reuse"
)

// Commit is one non-merge commit since the last release.
type Commit struct {
	SHA     string
	Author  string
	Message string
	Paths   []string
}

// Input is everything the decision needs from git.
type Input struct {
	// Last is the last release version, empty or "0.0.0" when there is none.
	Last string
	// Head is the version of a release tag on the run's commit, if any.
	Head string
	// Covered is true when a newer release tag contains the run's commit.
	Covered bool
	// Force is "", "major", "minor", or "patch".
	Force   string
	Commits []Commit
}

// CountedCommit is a commit that took part in the decision.
type CountedCommit struct {
	SHA     string `json:"sha"`
	Subject string `json:"subject"`
	Kind    string `json:"kind"`
}

// Decision is the result of Evaluate.
type Decision struct {
	Action  string          `json:"action"`
	Version string          `json:"version"`
	Bump    string          `json:"bump"`
	Forced  bool            `json:"forced"`
	Reason  string          `json:"reason"`
	Commits []CountedCommit `json:"commits"`
}

// Evaluate applies the rules in contracts/decision.md. It never releases on
// an error.
func Evaluate(in Input) (Decision, error) {
	switch in.Force {
	case "", "major", "minor", "patch":
	default:
		return Decision{}, fmt.Errorf("unknown bump level %q", in.Force)
	}

	if in.Head != "" {
		if _, _, _, err := parseVersion(in.Head); err != nil {
			return Decision{}, err
		}
		return Decision{
			Action:  ActionReuse,
			Version: in.Head,
			Reason:  fmt.Sprintf("commit already tagged v%s", in.Head),
			Commits: []CountedCommit{},
		}, nil
	}
	if in.Covered {
		return Decision{
			Action:  ActionNone,
			Reason:  "commit is already contained in a newer release tag",
			Commits: []CountedCommit{},
		}, nil
	}

	last := in.Last
	if last == "" {
		last = "0.0.0"
	}

	counted := []CountedCommit{}
	shipping := 0
	level := ""
	for _, c := range in.Commits {
		if Skipped(c.Message) {
			continue
		}
		kind := Kind(c)
		counted = append(counted, CountedCommit{
			SHA:     shortSHA(c.SHA),
			Subject: Subject(c.Message),
			Kind:    kind,
		})
		if AnyShipping(c.Paths) {
			shipping++
		}
		level = higher(level, kindLevel(kind))
	}

	if in.Force != "" {
		version, err := Apply(last, in.Force)
		if err != nil {
			return Decision{}, err
		}
		return Decision{
			Action:  ActionRelease,
			Version: version,
			Bump:    in.Force,
			Forced:  true,
			Reason:  fmt.Sprintf("forced %s bump from %s", in.Force, last),
			Commits: counted,
		}, nil
	}

	if shipping == 0 {
		return Decision{
			Action:  ActionNone,
			Reason:  fmt.Sprintf("%d counted commits since %s, none touch a shipping path", len(counted), last),
			Commits: []CountedCommit{},
		}, nil
	}

	version, err := Apply(last, level)
	if err != nil {
		return Decision{}, err
	}
	return Decision{
		Action:  ActionRelease,
		Version: version,
		Bump:    level,
		Reason: fmt.Sprintf("%d counted commits, %d shipping; highest bump is %s",
			len(counted), shipping, level),
		Commits: counted,
	}, nil
}

func kindLevel(kind string) string {
	switch kind {
	case KindBreaking:
		return "major"
	case KindFeature:
		return "minor"
	default:
		return "patch"
	}
}

func higher(a, b string) string {
	rank := map[string]int{"": 0, "patch": 1, "minor": 2, "major": 3}
	if rank[b] > rank[a] {
		return b
	}
	return a
}

func shortSHA(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}
