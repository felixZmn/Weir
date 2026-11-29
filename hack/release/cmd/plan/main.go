package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/felix/weir/hack/release"
)

type stringsFlag []string

func (s *stringsFlag) String() string { return strings.Join(*s, ",") }

func (s *stringsFlag) Set(value string) error {
	*s = append(*s, value)
	return nil
}

type result struct {
	Next            string `json:"next"`
	Mark            string `json:"mark"`
	BuildOperator   bool   `json:"buildOperator"`
	BuildAPI        bool   `json:"buildApi"`
	PublishOperator bool   `json:"publishOperator"`
	PublishAPI      bool   `json:"publishApi"`
	PublishChart    bool   `json:"publishChart"`
	Error           string `json:"error,omitempty"`
}

func main() {
	var current string
	var labels, messages, paths stringsFlag
	var previousOperator, previousAPI, operatorDigest, apiDigest string
	var chartChanged, hasRelease bool
	flag.StringVar(&current, "current", "", "current chart version")
	flag.Var(&labels, "label", "pull request label, repeatable")
	flag.Var(&messages, "message", "commit message, repeatable")
	flag.Var(&paths, "path", "changed path, repeatable")
	flag.StringVar(&previousOperator, "previous-operator", "", "operator digest on the current release")
	flag.StringVar(&previousAPI, "previous-api", "", "api digest on the current release")
	flag.StringVar(&operatorDigest, "operator-digest", "", "operator digest from this build")
	flag.StringVar(&apiDigest, "api-digest", "", "api digest from this build")
	flag.BoolVar(&chartChanged, "chart-changed", false, "charts/weir changed since the recorded source commit")
	flag.BoolVar(&hasRelease, "has-release", false, "a semver GitHub Release already exists")
	flag.Parse()

	mark := release.SevereMark(labels, messages)
	next, nextErr := release.Next(current, mark)
	plan, decideErr := release.Decide(release.Input{
		Paths:            paths,
		HasRelease:       hasRelease,
		ChartChanged:     chartChanged,
		PreviousOperator: previousOperator,
		PreviousAPI:      previousAPI,
		OperatorDigest:   operatorDigest,
		APIDigest:        apiDigest,
	})
	out := result{
		Next:            next,
		Mark:            mark,
		BuildOperator:   plan.BuildOperator,
		BuildAPI:        plan.BuildAPI,
		PublishOperator: plan.PublishOperator,
		PublishAPI:      plan.PublishAPI,
		PublishChart:    plan.PublishChart,
	}
	failed := nextErr != nil || decideErr != nil
	if failed {
		out.PublishChart = false
		out.PublishOperator = false
		out.PublishAPI = false
		var parts []string
		if nextErr != nil {
			parts = append(parts, nextErr.Error())
		}
		if decideErr != nil {
			parts = append(parts, decideErr.Error())
		}
		out.Error = strings.Join(parts, "; ")
	}
	enc := json.NewEncoder(os.Stdout)
	if err := enc.Encode(out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if failed {
		os.Exit(1)
	}
}
