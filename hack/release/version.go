package release

import (
	"fmt"
	"strconv"
	"strings"
)

// Apply returns version with the bump level applied.
// level is "major", "minor", or "patch".
func Apply(version, level string) (string, error) {
	major, minor, patch, err := parseVersion(version)
	if err != nil {
		return "", err
	}
	switch level {
	case "patch":
		patch++
	case "minor":
		minor++
		patch = 0
	case "major":
		major++
		minor = 0
		patch = 0
	default:
		return "", fmt.Errorf("unknown bump level %q", level)
	}
	return fmt.Sprintf("%d.%d.%d", major, minor, patch), nil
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
