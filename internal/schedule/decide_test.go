package schedule

import (
	"testing"
	"time"
)

func limits() Limits {
	return Limits{Floor: 15 * time.Minute, Ceiling: 24 * time.Hour, Default: 15 * time.Minute}
}

func mondayMorning() time.Time {
	// 2026-01-05 is a Monday.
	return time.Date(2026, 1, 5, 10, 10, 0, 0, time.UTC)
}

func assertWait(t *testing.T, d Decision, last time.Time, min, max time.Duration, reason string) {
	t.Helper()
	if d.DueNow {
		t.Fatal("expected a scheduled time")
	}
	got := d.Next.Sub(last)
	if got < min || got > max {
		t.Fatalf("wait %s, want %s..%s", got, min, max)
	}
	if d.Reason != reason {
		t.Fatalf("reason %q, want %q", d.Reason, reason)
	}
}

func span(base time.Duration) (time.Duration, time.Duration) {
	return base, base + base/10
}

func TestFormatGap(t *testing.T) {
	if Format(0) != "now" || Format(-time.Second) != "now" {
		t.Fatal(Format(0))
	}
	if Format(15*time.Minute) != "15m" {
		t.Fatal(Format(15 * time.Minute))
	}
	if Format(15*time.Minute+47*time.Second) != "15m47s" {
		t.Fatal(Format(15*time.Minute + 47*time.Second))
	}
	if Format(time.Hour+5*time.Minute) != "1h5m" {
		t.Fatal(Format(time.Hour + 5*time.Minute))
	}
	if Format(26*time.Hour+24*time.Minute) != "26h24m" {
		t.Fatal(Format(26*time.Hour + 24*time.Minute))
	}
}

func TestPublisherAndDefault(t *testing.T) {
	last := mondayMorning()
	lim := limits()
	min, max := span(time.Hour)
	assertWait(t, Decide("feed-a", Input{LastFetch: &last, DocumentInterval: time.Hour}, lim), last, min, max, ReasonPublisher)

	min, max = span(15 * time.Minute)
	assertWait(t, Decide("feed-a", Input{LastFetch: &last}, lim), last, min, max, ReasonDefault)

	assertWait(t, Decide("feed-a", Input{LastFetch: &last, DocumentInterval: 5 * time.Minute}, lim), last, min, max, ReasonPublisher)

	min, max = span(24 * time.Hour)
	assertWait(t, Decide("feed-a", Input{LastFetch: &last, DocumentInterval: 7 * 24 * time.Hour}, lim), last, min, max, ReasonPublisher)
}

func TestQuietStretch(t *testing.T) {
	last := mondayMorning()
	lim := limits()
	min, max := span(time.Hour)
	for _, streak := range []int32{6, 7} {
		assertWait(t, Decide("feed-a", Input{LastFetch: &last, QuietStreak: streak}, lim), last, min, max, ReasonQuiet)
	}
	min, max = span(15 * time.Minute)
	assertWait(t, Decide("feed-a", Input{LastFetch: &last, QuietStreak: 0}, lim), last, min, max, ReasonDefault)
}

func TestIntervalSecondsIgnored(t *testing.T) {
	last := mondayMorning()
	lim := limits()
	base := Decide("feed-a", Input{LastFetch: &last}, lim)
	for _, sec := range []int32{300, 7200} {
		got := Decide("feed-a", Input{LastFetch: &last, IntervalSeconds: sec}, lim)
		if !got.Next.Equal(base.Next) || got.Reason != ReasonDefault {
			t.Fatalf("interval %d changed the schedule: %+v", sec, got)
		}
	}
}

func TestStableJitter(t *testing.T) {
	last := mondayMorning()
	lim := limits()
	in := Input{LastFetch: &last, DocumentInterval: time.Hour}
	a := Decide("feed-a", in, lim)
	again := Decide("feed-a", in, lim)
	if !a.Next.Equal(again.Next) {
		t.Fatalf("same inputs differ: %s vs %s", a.Next, again.Next)
	}
	b := Decide("feed-b", in, lim)
	if a.Next.Equal(b.Next) {
		t.Fatal("feed-a and feed-b share an instant")
	}
	wait := a.Next.Sub(last)
	if wait < time.Hour || wait > time.Hour+time.Hour/10 {
		t.Fatalf("jitter out of range: %s", wait)
	}
}

func TestFirstCheckHasNoJitter(t *testing.T) {
	d := Decide("feed-a", Input{}, limits())
	if !d.DueNow || !d.Next.IsZero() || d.Reason != ReasonFirst {
		t.Fatalf("%+v", d)
	}
}

func TestSkipHour(t *testing.T) {
	last := mondayMorning() // 10:10 UTC, 50 minutes left in hour 10
	lim := limits()
	d := Decide("feed-a", Input{LastFetch: &last, SkipHours: 1 << 10}, lim)
	nextHour := time.Date(2026, 1, 5, 11, 0, 0, 0, time.UTC)
	if d.Next.Before(nextHour) {
		t.Fatalf("next %s is before %s", d.Next, nextHour)
	}
	if d.Reason != ReasonSkip {
		t.Fatalf("reason %q", d.Reason)
	}
}

func TestSkipUnderOneHourIgnored(t *testing.T) {
	last := mondayMorning()
	lim := limits()
	var hours int32
	for h := 0; h < 24; h++ {
		hours |= 1 << uint(h)
	}
	var days int32 = (1 << 7) - 1
	min, max := span(15 * time.Minute)
	assertWait(t, Decide("feed-a", Input{LastFetch: &last, SkipHours: hours, SkipDays: days}, lim), last, min, max, ReasonDefault)
}

func TestZeroAndNegativeDocumentInterval(t *testing.T) {
	last := mondayMorning()
	lim := limits()
	min, max := span(15 * time.Minute)
	assertWait(t, Decide("feed-a", Input{LastFetch: &last, DocumentInterval: 0}, lim), last, min, max, ReasonDefault)
	assertWait(t, Decide("feed-a", Input{LastFetch: &last, DocumentInterval: -5 * time.Minute}, lim), last, min, max, ReasonDefault)
}

func TestSkipCanPassCeiling(t *testing.T) {
	last := mondayMorning()
	lim := limits()
	// Monday through Saturday skipped. Next open instant is Sunday 00:00.
	var days int32
	for d := 0; d < 6; d++ {
		days |= 1 << uint(d)
	}
	got := Decide("feed-a", Input{LastFetch: &last, SkipDays: days}, lim)
	if got.Reason != ReasonSkip {
		t.Fatalf("reason %q", got.Reason)
	}
	if got.Next.Sub(last) <= 24*time.Hour {
		t.Fatalf("skip was clamped to the ceiling: %s", got.Next.Sub(last))
	}
}
