package logsafe

import "strings"

// String strips CR and LF so a user-controlled value cannot forge a log line.
// CodeQL go/log-injection treats strings.ReplaceAll of those characters as a sanitizer.
func String(s string) string {
	s = strings.ReplaceAll(s, "\n", "")
	s = strings.ReplaceAll(s, "\r", "")
	return s
}
