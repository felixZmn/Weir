package sanitize

import "github.com/microcosm-cc/bluemonday"

var policy = bluemonday.UGCPolicy()

// HTML sanitizes feed item HTML for durable storage.
func HTML(in string) string {
	return policy.Sanitize(in)
}
