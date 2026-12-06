package release

import "testing"

func TestApply(t *testing.T) {
	cases := []struct {
		version string
		level   string
		want    string
	}{
		{"1.4.2", "patch", "1.4.3"},
		{"1.4.2", "minor", "1.5.0"},
		{"1.4.2", "major", "2.0.0"},
		{"0.0.0", "patch", "0.0.1"},
		{"0.0.0", "minor", "0.1.0"},
		{"0.0.0", "major", "1.0.0"},
		{"0.4.2", "major", "1.0.0"},
		{"1.9.9", "minor", "1.10.0"},
	}
	for _, tc := range cases {
		got, err := Apply(tc.version, tc.level)
		if err != nil {
			t.Fatalf("Apply(%q, %q): %v", tc.version, tc.level, err)
		}
		if got != tc.want {
			t.Fatalf("Apply(%q, %q) = %q, want %q", tc.version, tc.level, got, tc.want)
		}
	}
}

func TestApplyRejects(t *testing.T) {
	for _, version := range []string{"1.2", "01.2.3", "1.2.x", "", "1.2.3.4", "-1.2.3", "v1.2.3"} {
		if _, err := Apply(version, "patch"); err == nil {
			t.Fatalf("Apply(%q) accepted a malformed version", version)
		}
	}
	for _, level := range []string{"", "incompatible", "breaking", "Patch"} {
		if _, err := Apply("1.2.3", level); err == nil {
			t.Fatalf("Apply with level %q was accepted", level)
		}
	}
}
