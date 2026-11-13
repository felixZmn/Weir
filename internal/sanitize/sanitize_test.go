package sanitize

import "testing"

func TestHTMLStripsScript(t *testing.T) {
	out := HTML(`<p>hi</p><script>alert(1)</script><a href="https://x.test">x</a>`)
	if contains(out, "<script") || contains(out, "alert") {
		t.Fatalf("script not removed: %s", out)
	}
	if !contains(out, "<p>") {
		t.Fatalf("expected paragraph kept: %s", out)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 ||
		(len(s) > 0 && indexOf(s, sub) >= 0))
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
