package ion

import (
	"context"
	"sync"

	"golang.org/x/time/rate"
)

type Limiter interface {
	Check(ctx context.Context, key string) error
}

type LimiterFunc func(rps float64) Limiter

func UseLimiter(f LimiterFunc) {
	NewLimiter = f
}

var NewLimiter LimiterFunc = func(rps float64) Limiter {
	return &limiter{rps: rps, limiters: make(map[string]*rate.Limiter)}
}

type limiter struct {
	mu       sync.Mutex
	rps      float64
	limiters map[string]*rate.Limiter
}

func (l *limiter) Check(ctx context.Context, key string) error {
	r := l.of(key)
	if r.Allow() {
		return nil
	}
	return r.Wait(ctx)
}

// of returns the limiter of key, creating it on first use.
func (l *limiter) of(key string) *rate.Limiter {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.limiters[key]; !ok {
		l.limiters[key] = rate.NewLimiter(rate.Limit(l.rps), 1)
	}
	return l.limiters[key]
}
