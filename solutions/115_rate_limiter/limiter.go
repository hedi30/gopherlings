// A token bucket is the rate limiter behind most APIs you have ever been
// throttled by. Picture a bucket that holds at most `burst` tokens and is
// refilled at `rate` tokens per second. Every request takes one token; when
// the bucket is empty, the request is rejected (Allow) or has to wait (Wait).
//
//	rate = 2/s, burst = 3
//	t=0.0s  bucket 3  -> 3 requests pass, bucket 0, the 4th is rejected
//	t=0.5s  bucket 1  -> 1 more passes
//	t=9.9s  bucket 3  -> never more than burst: tokens don't pile up forever
//
// The trick is that nothing ticks in the background. The limiter stores the
// token count and the time it last looked; whenever someone asks, it first
// adds `elapsed * rate` tokens (capped at burst) and only then decides.
// Tokens are fractional (float64): after 0.25s at 2/s you have half a token.
//
// Time comes from an injected Clock (clock.go), so the tests can control it
// precisely. Never call time.Now or time.After directly in this package!
//
// Read README.md, then implement the TODOs in limiter.go and middleware.go.

package ratelimit

import (
	"context"
	"math"
	"sync"
	"time"
)

// Limiter is a token-bucket rate limiter. It is safe for concurrent use.
type Limiter struct {
	mu     sync.Mutex
	clock  Clock
	rate   float64 // tokens added per second
	burst  int     // bucket capacity
	tokens float64 // tokens available at time last
	last   time.Time
}

// New returns a limiter that allows rate events per second with bursts of up
// to burst events. The bucket starts full. A nil clock means SystemClock.
// New panics if rate <= 0 or burst < 1.
func New(rate float64, burst int, clock Clock) *Limiter {
	if rate <= 0 || burst < 1 {
		panic("ratelimit: rate must be > 0 and burst >= 1")
	}
	if clock == nil {
		clock = SystemClock
	}
	return &Limiter{
		clock:  clock,
		rate:   rate,
		burst:  burst,
		tokens: float64(burst),
		last:   clock.Now(),
	}
}

// refill adds the tokens earned since l.last, capped at burst, and moves
// l.last to now. If the clock went backwards, it adds nothing (but still
// moves l.last). The caller must hold l.mu.
func (l *Limiter) refill() {
	now := l.clock.Now()
	if elapsed := now.Sub(l.last); elapsed > 0 {
		l.tokens = min(float64(l.burst), l.tokens+elapsed.Seconds()*l.rate)
	}
	l.last = now
}

// Tokens returns the number of tokens available right now.
func (l *Limiter) Tokens() float64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.refill()
	return l.tokens
}

// Allow is shorthand for AllowN(1).
func (l *Limiter) Allow() bool { return l.AllowN(1) }

// AllowN reports whether n events may happen now. If so, it takes n tokens;
// if not, it takes nothing (all or nothing). n <= 0 is always allowed and
// takes nothing; n > burst is never allowed.
func (l *Limiter) AllowN(n int) bool {
	if n <= 0 {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.refill()
	if float64(n) > l.tokens {
		return false
	}
	l.tokens -= float64(n)
	return true
}

// Delay returns how long until one token will be available: 0 if one is
// available now. It takes no tokens. The result is rounded UP to the next
// nanosecond, so that after waiting exactly Delay() a token really is there.
func (l *Limiter) Delay() time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.refill()
	return l.delayLocked()
}

// delayLocked is Delay without locking or refilling.
func (l *Limiter) delayLocked() time.Duration {
	if l.tokens >= 1 {
		return 0
	}
	return time.Duration(math.Ceil((1 - l.tokens) / l.rate * float64(time.Second)))
}

// Wait blocks until a token is available and takes it, or until ctx is done.
// If ctx is already done, Wait returns ctx.Err() right away without taking a
// token. While waiting it must use l.clock.After, never time.Sleep, and it
// must give up as soon as ctx is done, returning ctx.Err().
func (l *Limiter) Wait(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		l.mu.Lock()
		l.refill()
		if l.tokens >= 1 {
			l.tokens--
			l.mu.Unlock()
			return nil
		}
		d := l.delayLocked()
		l.mu.Unlock()

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-l.clock.After(d):
			// Someone else may have grabbed the token meanwhile: loop and re-check.
		}
	}
}
