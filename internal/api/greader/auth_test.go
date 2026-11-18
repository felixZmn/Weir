package greader

import "testing"

func TestParseGoogleLoginAuth(t *testing.T) {
	cases := []struct {
		in, want, reason string
	}{
		{"", "", "missing_header"},
		{"Bearer abc", "", "bad_scheme"},
		{"GoogleLogin abc", "", "bad_scheme"},
		{"GoogleLogin auth=", "", "empty_token"},
		{"GoogleLogin auth=tok", "tok", ""},
		{"GoogleLogin auth=user/tok", "tok", ""},
		{"GoogleLogin auth=felix@x.com/tok", "tok", ""},
		{"GoogleLogin Auth=tok", "tok", ""},
		{"googlelogin auth=tok", "tok", ""},
		{"GoogleLogin auth=user/", "user/", ""}, // suffix empty → fall back to other candidates
	}
	for _, tc := range cases {
		got, reason := parseGoogleLoginAuth(tc.in)
		if got != tc.want || reason != tc.reason {
			t.Fatalf("%q: got (%q,%q) want (%q,%q)", tc.in, got, reason, tc.want, tc.reason)
		}
	}
}
