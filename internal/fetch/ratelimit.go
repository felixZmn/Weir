package fetch

import (
	"context"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// HostLimiter rate-limits fetches per host.
type HostLimiter struct {
	mu       sync.Mutex
	limiters map[string]*rate.Limiter
	every    time.Duration
}

func NewHostLimiter(every time.Duration) *HostLimiter {
	if every <= 0 {
		every = 10 * time.Second
	}
	return &HostLimiter{
		limiters: make(map[string]*rate.Limiter),
		every:    every,
	}
}

func (h *HostLimiter) Wait(ctx context.Context, host string) error {
	h.mu.Lock()
	lim, ok := h.limiters[host]
	if !ok {
		lim = rate.NewLimiter(rate.Every(h.every), 1)
		h.limiters[host] = lim
	}
	h.mu.Unlock()
	if ctx == nil {
		ctx = context.Background()
	}
	return lim.Wait(ctx)
}
