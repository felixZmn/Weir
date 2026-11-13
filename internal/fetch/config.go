package fetch

import "time"

// Config holds operator fetch/reconcile knobs.
type Config struct {
	DefaultInterval   time.Duration
	FetchTimeout      time.Duration
	MaxBodyBytes      int64
	RedirectLimit     int
	BackoffInitial    time.Duration
	BackoffFactor     float64
	BackoffCap        time.Duration
	PerHostInterval   time.Duration
	SSRFAllowCIDRs    []string
	SSRFAllowHosts    []string
}

// Defaults returns research.md defaults.
func Defaults() Config {
	return Config{
		DefaultInterval: 15 * time.Minute,
		FetchTimeout:    30 * time.Second,
		MaxBodyBytes:    5 << 20, // 5 MiB
		RedirectLimit:   5,
		BackoffInitial:  time.Minute,
		BackoffFactor:   2,
		BackoffCap:      time.Hour,
		PerHostInterval: 10 * time.Second,
	}
}
