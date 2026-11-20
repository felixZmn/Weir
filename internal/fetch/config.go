package fetch

import (
	"fmt"
	"time"
)

// Config holds operator fetch/reconcile knobs.
type Config struct {
	DefaultInterval time.Duration
	Floor           time.Duration
	Ceiling         time.Duration
	FetchTimeout    time.Duration
	MaxBodyBytes    int64
	RedirectLimit   int
	// BackoffInitial, BackoffFactor, and BackoffCap are unused.
	// The schedule package owns the failure curve.
	BackoffInitial  time.Duration
	BackoffFactor   float64
	BackoffCap      time.Duration
	PerHostInterval time.Duration
	MaxConcurrent   int
	SSRFAllowCIDRs  []string
	SSRFAllowHosts  []string
}

// Defaults returns the installation limits from the smart-fetch spec.
func Defaults() Config {
	return Config{
		DefaultInterval: 15 * time.Minute,
		Floor:           15 * time.Minute,
		Ceiling:         24 * time.Hour,
		FetchTimeout:    30 * time.Second,
		MaxBodyBytes:    5 << 20, // 5 MiB
		RedirectLimit:   5,
		BackoffInitial:  time.Minute,
		BackoffFactor:   2,
		BackoffCap:      time.Hour,
		PerHostInterval: 10 * time.Second,
		MaxConcurrent:   8,
	}
}

// Normalize checks the installation limits. Any value outside its range
// returns Defaults and an error so a bad setting is never mixed with a valid one.
func Normalize(c Config) (Config, error) {
	ok := c.Floor >= time.Minute &&
		c.Ceiling > c.Floor &&
		c.Ceiling <= 7*24*time.Hour &&
		c.DefaultInterval >= c.Floor &&
		c.DefaultInterval <= c.Ceiling &&
		c.PerHostInterval >= time.Second &&
		c.PerHostInterval <= time.Hour &&
		c.MaxConcurrent >= 1 &&
		c.MaxConcurrent <= 64
	if !ok {
		return Defaults(), fmt.Errorf("fetch limits out of range")
	}
	return c, nil
}
