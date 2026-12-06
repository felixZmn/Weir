package release

import (
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var releaseTag = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

// ReleaseTags keeps only names of the form vX.Y.Z, sorted lowest to highest
// by version. Pre-release and hand-made names are ignored.
func ReleaseTags(names []string) []string {
	var tags []string
	for _, name := range names {
		name = strings.TrimSpace(name)
		if releaseTag.MatchString(name) {
			tags = append(tags, name)
		}
	}
	sort.Slice(tags, func(i, j int) bool { return tagLess(tags[i], tags[j]) })
	return tags
}

func tagLess(a, b string) bool {
	pa, pb := tagParts(a), tagParts(b)
	for i := range pa {
		if pa[i] != pb[i] {
			return pa[i] < pb[i]
		}
	}
	return false
}

func tagParts(tag string) [3]int {
	m := releaseTag.FindStringSubmatch(tag)
	var out [3]int
	for i := 0; i < 3; i++ {
		out[i], _ = strconv.Atoi(m[i+1])
	}
	return out
}

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

func gitLines(dir string, args ...string) ([]string, error) {
	out, err := git(dir, args...)
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, line := range strings.Split(out, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return lines, nil
}

// LastRelease returns the highest release tag reachable from sha, or "".
func LastRelease(dir, sha string) (string, error) {
	names, err := gitLines(dir, "tag", "--merged", sha)
	if err != nil {
		return "", err
	}
	tags := ReleaseTags(names)
	if len(tags) == 0 {
		return "", nil
	}
	return tags[len(tags)-1], nil
}

// HeadTag returns the highest release tag that points at sha, or "".
func HeadTag(dir, sha string) (string, error) {
	names, err := gitLines(dir, "tag", "--points-at", sha)
	if err != nil {
		return "", err
	}
	tags := ReleaseTags(names)
	if len(tags) == 0 {
		return "", nil
	}
	return tags[len(tags)-1], nil
}

// Covered reports whether a release tag that does not point at sha contains it.
func Covered(dir, sha string) (bool, error) {
	containing, err := gitLines(dir, "tag", "--contains", sha)
	if err != nil {
		return false, err
	}
	pointing, err := gitLines(dir, "tag", "--points-at", sha)
	if err != nil {
		return false, err
	}
	at := map[string]bool{}
	for _, name := range pointing {
		at[name] = true
	}
	for _, tag := range ReleaseTags(containing) {
		if !at[tag] {
			return true, nil
		}
	}
	return false, nil
}

// CommitsSince lists non-merge commits after lastTag up to sha, oldest first.
// With an empty lastTag it lists every commit reachable from sha.
func CommitsSince(dir, lastTag, sha string) ([]Commit, error) {
	rng := sha
	if lastTag != "" {
		rng = lastTag + ".." + sha
	}
	shas, err := gitLines(dir, "rev-list", "--no-merges", "--reverse", rng)
	if err != nil {
		return nil, err
	}
	commits := make([]Commit, 0, len(shas))
	for _, id := range shas {
		author, err := git(dir, "log", "-1", "--format=%an", id)
		if err != nil {
			return nil, err
		}
		message, err := git(dir, "log", "-1", "--format=%B", id)
		if err != nil {
			return nil, err
		}
		raw, err := git(dir, "diff-tree", "--root", "--no-commit-id", "--name-only", "-r", "-z", id)
		if err != nil {
			return nil, err
		}
		var paths []string
		for _, p := range strings.Split(raw, "\x00") {
			if p != "" {
				paths = append(paths, p)
			}
		}
		commits = append(commits, Commit{
			SHA:     id,
			Author:  strings.TrimSpace(author),
			Message: strings.TrimRight(message, "\n"),
			Paths:   paths,
		})
	}
	return commits, nil
}

// Plan reads git for sha and evaluates the release decision. force is "",
// "major", "minor", or "patch".
func Plan(dir, sha, force string) (Decision, error) {
	head, err := HeadTag(dir, sha)
	if err != nil {
		return Decision{}, err
	}
	covered, err := Covered(dir, sha)
	if err != nil {
		return Decision{}, err
	}
	last, err := LastRelease(dir, sha)
	if err != nil {
		return Decision{}, err
	}
	commits, err := CommitsSince(dir, last, sha)
	if err != nil {
		return Decision{}, err
	}
	return Evaluate(Input{
		Last:    strings.TrimPrefix(last, "v"),
		Head:    strings.TrimPrefix(head, "v"),
		Covered: covered,
		Force:   force,
		Commits: commits,
	})
}
