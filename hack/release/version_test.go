package release

import "testing"

func TestNext(t *testing.T) {
	cases := []struct {
		current string
		mark    string
		want    string
	}{
		{"0.1.0", "", "0.1.1"},
		{"0.1.4", "incompatible", "0.2.0"},
		{"0.4.2", "breaking", "1.0.0"},
		{"1.2.3", "breaking", "2.0.0"},
		{"1.2.3", "incompatible", "1.3.0"},
	}
	for _, tc := range cases {
		got, err := Next(tc.current, tc.mark)
		if err != nil {
			t.Fatalf("Next(%q, %q): %v", tc.current, tc.mark, err)
		}
		if got != tc.want {
			t.Fatalf("Next(%q, %q) = %q, want %q", tc.current, tc.mark, got, tc.want)
		}
	}
	if _, err := Next("0.1.0", "nope"); err == nil {
		t.Fatal("unknown mark returned nil error")
	}
	if _, err := Next("v0.1.0", ""); err == nil {
		t.Fatal("unparsable version returned nil error")
	}
}

func TestSevereMark(t *testing.T) {
	if got := SevereMark(nil, nil); got != "" {
		t.Fatalf("no mark = %q", got)
	}
	if got := SevereMark([]string{"release:breaking"}, nil); got != "breaking" {
		t.Fatalf("label breaking = %q", got)
	}
	if got := SevereMark(nil, []string{"subject\n\nRelease-As: breaking\n"}); got != "breaking" {
		t.Fatalf("trailer breaking = %q", got)
	}
	if got := SevereMark([]string{"release:incompatible"}, nil); got != "incompatible" {
		t.Fatalf("label incompatible = %q", got)
	}
	if got := SevereMark(nil, []string{"Release-As: incompatible"}); got != "incompatible" {
		t.Fatalf("trailer incompatible = %q", got)
	}
	got := SevereMark(
		[]string{"release:incompatible", "release:breaking"},
		[]string{"Release-As: incompatible"},
	)
	if got != "breaking" {
		t.Fatalf("both marks = %q, want breaking", got)
	}
}
