package web

import (
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const (
	limiterSweep = 10 * time.Minute
	maxBuckets   = 32_768
)

// shortcut: global mutex with 10-min sweep on request path; shard if contention appears.
type limiter struct {
	every   time.Duration
	burst   int
	mu      sync.Mutex
	buckets map[string]*rate.Limiter
	swept   time.Time
}

func newLimiter(every time.Duration, burst int) *limiter {
	return &limiter{every: every, burst: burst, buckets: map[string]*rate.Limiter{}, swept: time.Now()}
}

func (l *limiter) allow(actor []byte) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if since := time.Since(l.swept); since > limiterSweep || len(l.buckets) >= maxBuckets && since >= time.Second {
		l.swept = time.Now()
		for key, b := range l.buckets {
			if b.Tokens() >= float64(l.burst) {
				delete(l.buckets, key)
			}
		}
	}
	b := l.buckets[string(actor)]
	if b == nil {
		if len(l.buckets) >= maxBuckets {
			return false
		}
		b = rate.NewLimiter(rate.Every(l.every), l.burst)
		l.buckets[string(actor)] = b
	}
	return b.Allow()
}
