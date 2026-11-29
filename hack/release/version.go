package release

import (
	"fmt"
	"strconv"
	"strings"
)

// Next returns the chart version after current for mark.
// mark is "", "incompatible", or "breaking".
func Next(current, mark string) (string, error) {
	major, minor, patch, err := parseVersion(current)
	if err != nil {
		return "", err
	}
	switch mark {
	case "":
		patch++
	case "incompatible":
		minor++
		patch = 0
	case "breaking":
		major++
		minor = 0
		patch = 0
	default:
		return "", fmt.Errorf("unknown mark %q", mark)
	}
	return fmt.Sprintf("%d.%d.%d", major, minor, patch), nil
}

// SevereMark returns "breaking", "incompatible", or "" from pull-request
// labels and commit messages. Breaking wins.
func SevereMark(labels, messages []string) string {
	mark := ""
	consider := func(next string) {
		if next == "breaking" || (next == "incompatible" && mark != "breaking") {
			mark = next
		}
	}
	for _, label := range labels {
		switch label {
		case "release:breaking":
			consider("breaking")
		case "release:incompatible":
			consider("incompatible")
		}
	}
	for _, message := range messages {
		if trailer(message, "Release-As: breaking") {
			consider("breaking")
		}
		if trailer(message, "Release-As: incompatible") {
			consider("incompatible")
		}
	}
	return mark
}

func trailer(message, want string) bool {
	for _, line := range strings.Split(message, "\n") {
		if strings.TrimSpace(line) == want {
			return true
		}
	}
	return false
}

func parseVersion(current string) (int, int, int, error) {
	parts := strings.Split(current, ".")
	if len(parts) != 3 {
		return 0, 0, 0, fmt.Errorf("unparsable version %q", current)
	}
	nums := make([]int, 3)
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 || part != strconv.Itoa(n) {
			return 0, 0, 0, fmt.Errorf("unparsable version %q", current)
		}
		nums[i] = n
	}
	return nums[0], nums[1], nums[2], nil
}
