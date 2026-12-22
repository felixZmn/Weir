package logsafe

import (
	"strings"
	"testing"
)

func TestStringStripsCRLF(t *testing.T) {
	in := "ok\nlevel=INFO msg=\"forged\"\r\nstill"
	got := String(in)
	if strings.ContainsAny(got, "\n\r") {
		t.Fatalf("sanitized value still contains a line break: %q", got)
	}
	want := "oklevel=INFO msg=\"forged\"still"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestStringLeavesSafeInput(t *testing.T) {
	in := "/reader/api/0/token"
	if got := String(in); got != in {
		t.Fatalf("got %q want %q", got, in)
	}
}
