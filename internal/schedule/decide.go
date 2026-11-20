package schedule

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"time"
)

const (
	ReasonFirst       = "Waiting for the first check"
	ReasonPublisher   = "Following the publisher's schedule"
	ReasonDefault     = "On the default schedule"
	ReasonQuiet       = "Waiting longer because nothing new was published"
	ReasonFailed      = "Waiting after a failed check"
	ReasonServer      = "Waiting because the server asked"
	ReasonUnavailable = "Waiting because the feed address is unavailable"
	ReasonSkip        = "Waiting because the publisher asked not to be checked now"
	ReasonSite        = "Waiting for this site's turn"

	maxServerWait = 7 * 24 * time.Hour
)

// Limits are the installation bounds for one operator process.
type Limits struct {
	Floor   time.Duration
	Ceiling time.Duration
	Default time.Duration
}

// Input is the stored schedule state Decide reads.
// IntervalSeconds is accepted and ignored: spec.intervalSeconds is not a schedule input.
type Input struct {
	LastFetch           *time.Time
	ConsecutiveFails    int32
	ConsecutiveNotFound int32
	QuietStreak         int32
	DocumentInterval    time.Duration
	CacheInterval       time.Duration
	ServerWait          time.Duration
	SkipHours           int32
	SkipDays            int32
	Blocked             bool
	IntervalSeconds     int32
}

// Decision is the next check instant and the single phrase that explains it.
type Decision struct {
	Next   time.Time
	Reason string
	DueNow bool
}

type candidate struct {
	wait   time.Duration
	reason string
	prio   int
	exempt bool
}

const (
	prioServer = iota
	prioSkip
	prioUnavailable
	prioFailed
	prioQuiet
	prioPublisher
	prioDefault
)

// Format renders a check gap the way an operator reads it: 15m, 15m47s, 1h5m.
// A gap that is not in the future is "now".
func Format(d time.Duration) string {
	if d <= 0 {
		return "now"
	}
	d = d.Round(time.Second)
	hours := d / time.Hour
	minutes := (d % time.Hour) / time.Minute
	seconds := (d % time.Minute) / time.Second
	var b []byte
	if hours > 0 {
		b = fmt.Appendf(b, "%dh", hours)
	}
	if minutes > 0 {
		b = fmt.Appendf(b, "%dm", minutes)
	}
	if seconds > 0 {
		b = fmt.Appendf(b, "%ds", seconds)
	}
	if len(b) == 0 {
		return "now"
	}
	return string(b)
}

// Decide returns the next check time anchored to LastFetch.
// The same inputs always produce the same Next. A nil LastFetch is due immediately
// and carries no jitter.
func Decide(feedName string, in Input, lim Limits) Decision {
	if in.LastFetch == nil {
		return Decision{DueNow: true, Reason: ReasonFirst}
	}
	last := in.LastFetch.UTC()

	var best candidate
	if in.ConsecutiveFails > 0 {
		best = failureCandidate(in, lim)
		if in.ServerWait > 0 {
			wait := in.ServerWait
			if wait > maxServerWait {
				wait = maxServerWait
			}
			best = later(best, candidate{wait: wait, reason: ReasonServer, prio: prioServer, exempt: true})
		}
	} else {
		best = successCandidate(in, lim)
	}
	if wait, ok := skipWait(last, best.wait, in.SkipHours, in.SkipDays); ok {
		best = later(best, candidate{wait: wait, reason: ReasonSkip, prio: prioSkip, exempt: true})
	}
	if best.wait < lim.Floor {
		best.wait = lim.Floor
	}
	if best.wait > lim.Ceiling && !best.exempt {
		best.wait = lim.Ceiling
	}
	// A floor raise can land inside a skip window that the first pass did not see.
	if wait, ok := skipWait(last, best.wait, in.SkipHours, in.SkipDays); ok && wait > best.wait {
		best.wait = wait
		best.reason = ReasonSkip
		best.exempt = true
	}
	if best.wait > lim.Ceiling && !best.exempt {
		best.wait = lim.Ceiling
	}
	return Decision{
		Next:   last.Add(withJitter(feedName, best.wait)),
		Reason: best.reason,
	}
}

func successCandidate(in Input, lim Limits) candidate {
	doc := in.DocumentInterval
	if doc < 0 {
		doc = 0
	}
	cache := in.CacheInterval
	if cache < 0 {
		cache = 0
	}
	base := doc
	if cache > base {
		base = cache
	}
	signal := base > 0
	if base == 0 {
		base = lim.Default
	}
	if base < lim.Floor {
		base = lim.Floor
	}
	if base > lim.Ceiling {
		base = lim.Ceiling
	}
	mult := 1
	if in.QuietStreak >= 6 {
		mult = 4
	} else if in.QuietStreak >= 3 {
		mult = 2
	}
	wait := base * time.Duration(mult)
	if wait > lim.Ceiling {
		wait = lim.Ceiling
	}
	reason := ReasonDefault
	prio := prioDefault
	if signal {
		reason = ReasonPublisher
		prio = prioPublisher
	}
	if in.QuietStreak >= 3 && mult > 1 {
		reason = ReasonQuiet
		prio = prioQuiet
	}
	return candidate{wait: wait, reason: reason, prio: prio}
}

func failureCandidate(in Input, lim Limits) candidate {
	if in.Blocked {
		return candidate{wait: lim.Ceiling, reason: ReasonFailed, prio: prioFailed}
	}
	if in.ConsecutiveNotFound >= 3 {
		return candidate{wait: lim.Ceiling, reason: ReasonUnavailable, prio: prioUnavailable}
	}
	return candidate{wait: failureWait(in.ConsecutiveFails, lim.Floor, lim.Ceiling), reason: ReasonFailed, prio: prioFailed}
}

func failureWait(fails int32, floor, ceiling time.Duration) time.Duration {
	if fails < 1 {
		fails = 1
	}
	wait := floor
	for i := int32(1); i < fails; i++ {
		if wait > ceiling/2 {
			return ceiling
		}
		wait *= 2
	}
	if wait > ceiling {
		return ceiling
	}
	return wait
}

func later(a, b candidate) candidate {
	if b.wait > a.wait || (b.wait == a.wait && b.prio < a.prio) {
		return b
	}
	return a
}

func withJitter(name string, wait time.Duration) time.Duration {
	if wait <= 0 {
		return 0
	}
	sum := sha256.Sum256([]byte(name))
	n := binary.BigEndian.Uint64(sum[:8])
	extra := wait.Nanoseconds() * int64(n%10001) / 100000
	return wait + time.Duration(extra)
}

func skipWait(last time.Time, proposed time.Duration, hours, days int32) (time.Duration, bool) {
	if allowedHours(hours, days) < 1 {
		return 0, false
	}
	end := last.Add(proposed)
	var target time.Time
	hit := false
	if skippedAt(last, hours, days) {
		target = nextOpen(last, hours, days)
		hit = true
	}
	if skippedAt(end, hours, days) {
		open := nextOpen(end, hours, days)
		if !hit || open.After(target) {
			target = open
		}
		hit = true
	}
	if !hit || !target.After(last) {
		return 0, false
	}
	return target.Sub(last), true
}

func allowedHours(hours, days int32) int {
	n := 0
	for d := 0; d < 7; d++ {
		if days&(1<<uint(d)) != 0 {
			continue
		}
		for h := 0; h < 24; h++ {
			if hours&(1<<uint(h)) == 0 {
				n++
			}
		}
	}
	return n
}

func skippedAt(t time.Time, hours, days int32) bool {
	u := t.UTC()
	if days&(1<<uint(weekdayBit(u))) != 0 {
		return true
	}
	if hours&(1<<uint(u.Hour())) != 0 {
		return true
	}
	return false
}

func weekdayBit(t time.Time) int {
	wd := t.UTC().Weekday()
	if wd == time.Sunday {
		return 6
	}
	return int(wd) - 1
}

func nextOpen(t time.Time, hours, days int32) time.Time {
	u := t.UTC()
	if !skippedAt(u, hours, days) {
		return u
	}
	start := u.Truncate(time.Hour).Add(time.Hour)
	for i := 0; i < 24*8; i++ {
		if !skippedAt(start, hours, days) {
			return start
		}
		start = start.Add(time.Hour)
	}
	return start
}
