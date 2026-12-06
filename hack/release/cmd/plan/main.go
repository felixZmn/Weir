// Command plan prints the release decision for a commit as JSON.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/felix/weir/hack/release"
)

func main() {
	var sha, bump, dir string
	flag.StringVar(&sha, "sha", "", "commit to release (required)")
	flag.StringVar(&bump, "bump", "auto", "auto, major, minor, or patch")
	flag.StringVar(&dir, "dir", ".", "repository directory")
	flag.Parse()

	if err := run(dir, sha, bump); err != nil {
		fmt.Fprintln(os.Stderr, "plan:", err)
		os.Exit(1)
	}
}

func run(dir, sha, bump string) error {
	if sha == "" {
		return fmt.Errorf("--sha is required")
	}
	force := ""
	switch bump {
	case "auto", "":
	case "major", "minor", "patch":
		force = bump
	default:
		return fmt.Errorf("--bump must be auto, major, minor, or patch, got %q", bump)
	}
	decision, err := release.Plan(dir, sha, force)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(decision)
}
