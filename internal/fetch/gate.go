package fetch

import (
	"sync"
	"time"
)

// Gate admits feed checks without blocking the caller.
// One feed per host is in flight, starts on one host are at least PerHostInterval
// apart, and the process never runs more than MaxConcurrent checks at once.
type Gate struct {
	mu       sync.Mutex
	max      int
	gap      time.Duration
	inFlight int
	busy     map[string]bool
	last     map[string]time.Time
}

func NewGate(max int, gap time.Duration) *Gate {
	if max < 1 {
		max = 8
	}
	if gap <= 0 {
		gap = 10 * time.Second
	}
	return &Gate{
		max:  max,
		gap:  gap,
		busy: map[string]bool{},
		last: map[string]time.Time{},
	}
}

// TryStart reports whether a check for host may begin at now.
// A false result does not wait.
func (g *Gate) TryStart(host string, now time.Time) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.inFlight >= g.max {
		return false
	}
	if g.busy[host] {
		return false
	}
	if last, ok := g.last[host]; ok && now.Before(last.Add(g.gap)) {
		return false
	}
	g.inFlight++
	g.busy[host] = true
	g.last[host] = now
	return true
}

// Release frees the in-flight slot for host. The host's next start is still
// held until gap after the previous start.
func (g *Gate) Release(host string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.busy[host] {
		delete(g.busy, host)
		if g.inFlight > 0 {
			g.inFlight--
		}
	}
}

// NextStart is the earliest instant a refused host may try again.
func (g *Gate) NextStart(host string, now time.Time) time.Time {
	g.mu.Lock()
	defer g.mu.Unlock()
	next := now
	if last, ok := g.last[host]; ok {
		at := last.Add(g.gap)
		if at.After(next) {
			next = at
		}
	}
	if g.inFlight >= g.max || g.busy[host] {
		if !next.After(now) {
			next = now.Add(time.Second)
		}
	}
	return next
}
