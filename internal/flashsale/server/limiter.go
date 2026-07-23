// Package server provides a local in-memory rate limiter that implements
// the Kratos ratelimit.Limiter interface. No external dependency needed.
package server

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-kratos/kratos/v3/internal/ratelimit"
)

// Ensure LocalLimiter satisfies Kratos' Limiter interface.
var _ ratelimit.Limiter = (*LocalLimiter)(nil)

// LocalLimiter is a local sliding-window rate limiter.
// Each window has a fixed capacity; requests beyond capacity are rejected.
// When the window advances, the counter resets automatically.
type LocalLimiter struct {
	// ---- config ----
	rate   int64
	window time.Duration

	// ---- state ----
	count    atomic.Int64
	windowStart atomic.Int64 // unix nano
	mu       sync.Mutex      // guards window rollover only (rare contention)
}

// LocalLimiterOption configures the LocalLimiter.
type LocalLimiterOption func(*LocalLimiter)

// WithRate sets max requests per window (default: 100).
func WithRate(n int64) LocalLimiterOption {
	return func(l *LocalLimiter) { l.rate = n }
}

// WithWindow sets the sliding window duration (default: 1s).
func WithWindow(d time.Duration) LocalLimiterOption {
	return func(l *LocalLimiter) { l.window = d }
}

// NewLocalLimiter creates a local in-memory limiter.
// Example: NewLocalLimiter(WithRate(5000), WithWindow(time.Second))
func NewLocalLimiter(opts ...LocalLimiterOption) *LocalLimiter {
	l := &LocalLimiter{
		rate:   100,         // 100 req/s default
		window: time.Second, // 1s window default
	}
	for _, o := range opts {
		o(l)
	}
	l.windowStart.Store(time.Now().UnixNano())
	return l
}

// Allow implements ratelimit.Limiter.
//
// Each call atomically increments the counter. If the current window has
// expired, the counter resets and a new window begins. If the counter
// exceeds the rate, the request is rejected.
func (l *LocalLimiter) Allow() (ratelimit.DoneFunc, error) {
	now := time.Now().UnixNano()
	start := l.windowStart.Load()

	// Fast path: within the same window, just incr and check
	if now-start < int64(l.window) {
		if l.count.Add(1) > l.rate {
			l.count.Add(-1) // rollback
			return nil, ratelimit.ErrLimitExceed
		}
		return l.doneFunc(), nil
	}

	// Slow path: window has expired, need to rotate
	l.mu.Lock()
	defer l.mu.Unlock()

	// Double-check after acquiring lock
	start = l.windowStart.Load()
	if now-start < int64(l.window) {
		// Another goroutine already rotated; fall back to fast path
		if l.count.Add(1) > l.rate {
			l.count.Add(-1)
			return nil, ratelimit.ErrLimitExceed
		}
		return l.doneFunc(), nil
	}

	// Rotate window
	l.windowStart.Store(now)
	l.count.Store(1)
	return l.doneFunc(), nil
}

func (l *LocalLimiter) doneFunc() ratelimit.DoneFunc {
	return func(info ratelimit.DoneInfo) {
		// On completion, decrement to free capacity for in-flight requests
		l.count.Add(-1)
	}
}

// Stats returns current limiter metrics.
func (l *LocalLimiter) Stats() map[string]interface{} {
	return map[string]interface{}{
		"rate":     l.rate,
		"window":   l.window.String(),
		"count":    l.count.Load(),
		"start_ns": l.windowStart.Load(),
	}
}
