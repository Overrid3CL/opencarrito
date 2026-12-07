package httpclient

import (
	"context"
	"sync"
	"time"
)

// RateLimiter blocks the caller until a request slot becomes available. It
// is intentionally a small interface so callers can plug their own
// implementation (e.g. distributed limiter) when needed.
type RateLimiter interface {
	Wait(ctx context.Context) error
}

// TokenBucket is a simple token-bucket limiter capped at burst tokens.
// Tokens are replenished at rate tokens/second. It is safe for concurrent
// use. A Wait call blocks until a token is available or ctx is cancelled.
type TokenBucket struct {
	mu       sync.Mutex
	rate     float64
	burst    float64
	tokens   float64
	last     time.Time
	timeFunc func() time.Time
}

// NewTokenBucket creates a TokenBucket allowing rate tokens per second up
// to burst tokens at once. Both must be > 0; otherwise the returned
// limiter never blocks (a no-op).
func NewTokenBucket(rate float64, burst int) *TokenBucket {
	if rate <= 0 || burst <= 0 {
		return nil
	}
	return &TokenBucket{
		rate:     rate,
		burst:    float64(burst),
		tokens:   float64(burst),
		last:     time.Now(),
		timeFunc: time.Now,
	}
}

// Wait blocks until a token is available, or ctx is done.
func (b *TokenBucket) Wait(ctx context.Context) error {
	for {
		b.mu.Lock()
		now := b.timeFunc()
		elapsed := now.Sub(b.last).Seconds()
		b.tokens = min64(b.burst, b.tokens+elapsed*b.rate)
		b.last = now
		if b.tokens >= 1 {
			b.tokens -= 1
			b.mu.Unlock()
			return nil
		}
		needed := 1 - b.tokens
		wait := time.Duration(needed/b.rate*float64(time.Second)) + time.Millisecond
		b.mu.Unlock()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
}

// CompositeLimiter chains multiple limiters. Each Wait call must succeed
// in every limiter (in declared order). Useful to enforce both per-second
// and per-minute caps on the same client.
type CompositeLimiter struct {
	limiters []RateLimiter
}

// NewCompositeLimiter builds a limiter that waits on every provided
// limiter sequentially. Nil entries are ignored.
func NewCompositeLimiter(limiters ...RateLimiter) *CompositeLimiter {
	out := make([]RateLimiter, 0, len(limiters))
	for _, l := range limiters {
		if l == nil {
			continue
		}
		out = append(out, l)
	}
	if len(out) == 0 {
		return nil
	}
	return &CompositeLimiter{limiters: out}
}

// Wait calls Wait on every wrapped limiter.
func (c *CompositeLimiter) Wait(ctx context.Context) error {
	for _, l := range c.limiters {
		if err := l.Wait(ctx); err != nil {
			return err
		}
	}
	return nil
}

func min64(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
