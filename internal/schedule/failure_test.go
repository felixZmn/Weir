package schedule

import (
	"testing"
	"time"
)

func TestFailureCurve(t *testing.T) {
	last := mondayMorning()
	lim := limits()
	cases := []struct {
		fails int32
		base  time.Duration
	}{
		{1, 15 * time.Minute},
		{2, 30 * time.Minute},
		{3, time.Hour},
	}
	for _, tc := range cases {
		min, max := span(tc.base)
		assertWait(t, Decide("feed-a", Input{LastFetch: &last, ConsecutiveFails: tc.fails}, lim), last, min, max, ReasonFailed)
	}
}

func TestQuietDoesNotLengthenFailure(t *testing.T) {
	last := mondayMorning()
	lim := limits()
	min, max := span(15 * time.Minute)
	assertWait(t, Decide("feed-a", Input{LastFetch: &last, ConsecutiveFails: 1, QuietStreak: 6}, lim), last, min, max, ReasonFailed)
}

func TestServerWaitBeatsCurve(t *testing.T) {
	last := mondayMorning()
	lim := limits()
	min, max := span(2 * time.Hour)
	assertWait(t, Decide("feed-a", Input{LastFetch: &last, ConsecutiveFails: 1, ServerWait: 7200 * time.Second}, lim), last, min, max, ReasonServer)
	capped := Decide("feed-a", Input{LastFetch: &last, ConsecutiveFails: 1, ServerWait: 8 * 24 * time.Hour}, lim)
	got := capped.Next.Sub(last)
	if got < 7*24*time.Hour || got > 7*24*time.Hour+7*24*time.Hour/10 {
		t.Fatalf("server wait %s", got)
	}
	if capped.Reason != ReasonServer {
		t.Fatalf("reason %q", capped.Reason)
	}
}

func TestNotFoundAndBlocked(t *testing.T) {
	last := mondayMorning()
	lim := limits()
	min, max := span(15 * time.Minute)
	assertWait(t, Decide("feed-a", Input{LastFetch: &last, ConsecutiveFails: 1, ConsecutiveNotFound: 1}, lim), last, min, max, ReasonFailed)
	min, max = span(30 * time.Minute)
	assertWait(t, Decide("feed-a", Input{LastFetch: &last, ConsecutiveFails: 2, ConsecutiveNotFound: 2}, lim), last, min, max, ReasonFailed)

	min, max = span(24 * time.Hour)
	assertWait(t, Decide("feed-a", Input{LastFetch: &last, ConsecutiveFails: 3, ConsecutiveNotFound: 3}, lim), last, min, max, ReasonUnavailable)
	assertWait(t, Decide("feed-a", Input{LastFetch: &last, ConsecutiveFails: 1, Blocked: true}, lim), last, min, max, ReasonFailed)
}

func TestSuccessReturnsToBase(t *testing.T) {
	last := mondayMorning()
	lim := limits()
	min, max := span(15 * time.Minute)
	assertWait(t, Decide("feed-a", Input{LastFetch: &last}, lim), last, min, max, ReasonDefault)
}
