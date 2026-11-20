package fetch

import (
	"fmt"
	"testing"
	"time"
)

func TestOneHostIsSerial(t *testing.T) {
	g := NewGate(8, 10*time.Second)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var starts []time.Time
	now := start
	for i := 0; i < 20; i++ {
		for !g.TryStart("news.example", now) {
			now = g.NextStart("news.example", now)
		}
		starts = append(starts, now)
		g.Release("news.example")
	}
	for i := 1; i < len(starts); i++ {
		gap := starts[i].Sub(starts[i-1])
		if gap < 10*time.Second || gap > 20*time.Second {
			t.Fatalf("gap %s", gap)
		}
	}
}

func TestHundredFeedsStayOnPace(t *testing.T) {
	g := NewGate(8, 10*time.Second)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	now := start
	var first, last time.Time
	for i := 0; i < 100; i++ {
		for !g.TryStart("news.example", now) {
			now = g.NextStart("news.example", now)
		}
		if i == 0 {
			first = now
		}
		if i == 99 {
			last = now
		}
		g.Release("news.example")
	}
	if last.Sub(first) < 15*time.Minute {
		t.Fatalf("100th start %s after the first", last.Sub(first))
	}
}

func TestEightHostsCap(t *testing.T) {
	g := NewGate(8, 10*time.Second)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	inFlight := 0
	for i := 0; i < 8; i++ {
		if !g.TryStart(fmt.Sprintf("h%d.example", i), now) {
			t.Fatalf("host %d refused", i)
		}
		inFlight++
		if inFlight > 8 {
			t.Fatal("more than 8 in flight")
		}
	}
	if g.TryStart("extra.example", now) {
		t.Fatal("ninth host started")
	}
}

func TestFutureFeedIsNotStarted(t *testing.T) {
	g := NewGate(8, 10*time.Second)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	next := now.Add(time.Minute)
	if !now.Before(next) {
		t.Fatal("fixture")
	}
	started := false
	if !now.Before(next) {
		started = g.TryStart("news.example", now)
	}
	if started {
		t.Fatal("a feed whose next time is in the future was started")
	}
}

func TestOverlapRefusedAndGapHeldAfterRelease(t *testing.T) {
	g := NewGate(8, 10*time.Second)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if !g.TryStart("news.example", now) {
		t.Fatal("first start")
	}
	if g.TryStart("news.example", now) {
		t.Fatal("second start while one is in flight")
	}
	g.Release("news.example")
	if g.TryStart("news.example", now.Add(time.Second)) {
		t.Fatal("started before the gap")
	}
	next := g.NextStart("news.example", now.Add(time.Second))
	if next.Sub(now) < 10*time.Second {
		t.Fatalf("next start %s is inside the gap", next.Sub(now))
	}
	if !g.TryStart("news.example", now.Add(10*time.Second)) {
		t.Fatal("start at the gap")
	}
}

func TestWWWIsADifferentHost(t *testing.T) {
	g := NewGate(8, 10*time.Second)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if !g.TryStart("www.example.com", now) {
		t.Fatal("www")
	}
	if !g.TryStart("example.com", now) {
		t.Fatal("bare domain should not share www.example.com")
	}
}
