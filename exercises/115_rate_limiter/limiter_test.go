package ratelimit

import (
	"context"
	"errors"
	"math"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func approx(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestStartsFullAndDrains(t *testing.T) {
	clk := newFakeClock()
	l := New(2, 3, clk)
	if got := l.Tokens(); !approx(got, 3) {
		t.Fatalf("new limiter has %v tokens, want 3 (the bucket starts full)", got)
	}
	for i := range 3 {
		if !l.Allow() {
			t.Fatalf("Allow() #%d = false, want true (burst is 3)", i+1)
		}
	}
	if l.Allow() {
		t.Fatalf("4th Allow() = true, want false: the bucket is empty and no time passed")
	}
	if got := l.Tokens(); !approx(got, 0) {
		t.Errorf("Tokens() = %v after draining, want 0", got)
	}
}

func TestRefillsOverTime(t *testing.T) {
	clk := newFakeClock()
	l := New(2, 3, clk) // 2 tokens per second
	for range 3 {
		l.Allow()
	}
	clk.Advance(250 * time.Millisecond)
	if got := l.Tokens(); !approx(got, 0.5) {
		t.Errorf("after 250ms at 2/s: Tokens() = %v, want 0.5", got)
	}
	if l.Allow() {
		t.Errorf("Allow() with 0.5 tokens = true, want false")
	}
	clk.Advance(250 * time.Millisecond)
	if !l.Allow() {
		t.Errorf("after 500ms at 2/s: Allow() = false, want true (one full token)")
	}
	if got := l.Tokens(); !approx(got, 0) {
		t.Errorf("Tokens() = %v after using the refilled token, want 0", got)
	}
}

func TestRefillIsCappedAtBurst(t *testing.T) {
	clk := newFakeClock()
	l := New(10, 4, clk)
	l.AllowN(4)
	clk.Advance(time.Hour)
	if got := l.Tokens(); !approx(got, 4) {
		t.Fatalf("after an hour: Tokens() = %v, want 4 (never more than burst)", got)
	}
	for i := range 4 {
		if !l.Allow() {
			t.Fatalf("Allow() #%d = false after a long idle period", i+1)
		}
	}
	if l.Allow() {
		t.Fatalf("5th Allow() = true: tokens piled up beyond burst")
	}
}

func TestRefillDoesNotDoubleCount(t *testing.T) {
	// Asking many times must not add the same elapsed time again and again.
	clk := newFakeClock()
	l := New(1, 10, clk)
	l.AllowN(10)
	clk.Advance(time.Second)
	for range 5 {
		l.Tokens()
	}
	if got := l.Tokens(); !approx(got, 1) {
		t.Fatalf("Tokens() = %v after 1s at 1/s (asked several times), want 1 - does refill update l.last?", got)
	}
}

func TestClockGoingBackwards(t *testing.T) {
	clk := newFakeClock()
	l := New(1, 5, clk)
	l.AllowN(5)
	start := clk.Now()
	clk.Set(start.Add(-time.Hour))
	if got := l.Tokens(); got < 0 || got > 1e-9 {
		t.Fatalf("after the clock jumped back: Tokens() = %v, want 0 (no negative refill)", got)
	}
	clk.Set(start.Add(-time.Hour + 2*time.Second))
	if got := l.Tokens(); !approx(got, 2) {
		t.Fatalf("2s after the backward jump: Tokens() = %v, want 2 (refill counts from the latest reading)", got)
	}
}

func TestAllowN(t *testing.T) {
	clk := newFakeClock()
	l := New(1, 5, clk)
	if !l.AllowN(0) || !l.AllowN(-3) {
		t.Errorf("AllowN(n <= 0) = false, want true")
	}
	if got := l.Tokens(); !approx(got, 5) {
		t.Errorf("AllowN(n <= 0) took tokens: Tokens() = %v, want 5", got)
	}
	if l.AllowN(6) {
		t.Errorf("AllowN(6) with burst 5 = true, want false")
	}
	if !l.AllowN(3) {
		t.Fatalf("AllowN(3) with 5 tokens = false, want true")
	}
	if l.AllowN(3) {
		t.Errorf("AllowN(3) with 2 tokens = true, want false")
	}
	if got := l.Tokens(); !approx(got, 2) {
		t.Errorf("a refused AllowN must take nothing: Tokens() = %v, want 2", got)
	}
}

func TestDelay(t *testing.T) {
	clk := newFakeClock()
	l := New(4, 2, clk) // a token every 250ms
	if got := l.Delay(); got != 0 {
		t.Errorf("Delay() with tokens available = %v, want 0", got)
	}
	l.AllowN(2)
	if got := l.Delay(); got != 250*time.Millisecond {
		t.Errorf("Delay() on empty bucket at 4/s = %v, want 250ms", got)
	}
	clk.Advance(100 * time.Millisecond)
	if got := l.Delay(); got != 150*time.Millisecond {
		t.Errorf("Delay() 100ms later = %v, want 150ms", got)
	}
	if got := l.Tokens(); !approx(got, 0.4) {
		t.Errorf("Delay() must not take tokens: Tokens() = %v, want 0.4", got)
	}

	// Rounding up: 1/3 s is not a whole number of nanoseconds.
	l3 := New(3, 1, clk)
	l3.Allow()
	d := l3.Delay()
	if d != 333333334*time.Nanosecond {
		t.Errorf("Delay() at 3/s = %v, want 333.333334ms (rounded up)", d)
	}
	clk.Advance(d)
	if !l3.Allow() {
		t.Errorf("after waiting exactly Delay() the token was not there (round up, not down)")
	}
}

func TestWaitImmediate(t *testing.T) {
	clk := newFakeClock()
	l := New(1, 1, clk)
	if err := l.Wait(context.Background()); err != nil {
		t.Fatalf("Wait with a token available = %v, want nil", err)
	}
	if got := l.Tokens(); !approx(got, 0) {
		t.Fatalf("Wait must take the token: Tokens() = %v, want 0", got)
	}
	if p := clk.Pending(); len(p) != 0 {
		t.Fatalf("Wait slept (%v) although a token was available", p)
	}
}

func TestWaitSleepsOnTheClock(t *testing.T) {
	clk := newFakeClock()
	l := New(2, 1, clk)
	l.Allow()

	done := make(chan error, 1)
	go func() { done <- l.Wait(context.Background()) }()

	clk.BlockUntil(t, 1)
	if p := clk.Pending(); len(p) != 1 || p[0] != 500*time.Millisecond {
		t.Fatalf("Wait is sleeping for %v, want exactly [500ms] (time until the next token)", p)
	}
	select {
	case err := <-done:
		t.Fatalf("Wait returned (%v) before the clock advanced", err)
	default:
	}
	clk.Advance(500 * time.Millisecond)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Wait = %v, want nil", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Wait did not return after the clock advanced")
	}
	if got := l.Tokens(); !approx(got, 0) {
		t.Errorf("Wait must take the token it waited for: Tokens() = %v, want 0", got)
	}
}

func TestWaitCanceled(t *testing.T) {
	clk := newFakeClock()
	l := New(1, 1, clk)

	// Already-canceled context: return at once, take nothing.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := l.Wait(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Wait(canceled ctx) = %v, want context.Canceled", err)
	}
	if got := l.Tokens(); !approx(got, 1) {
		t.Fatalf("Wait(canceled ctx) took a token: Tokens() = %v, want 1", got)
	}

	// Cancel while waiting.
	l.Allow()
	ctx, cancel = context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- l.Wait(ctx) }()
	clk.BlockUntil(t, 1)
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Wait = %v after cancel, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Wait kept waiting after its context was canceled")
	}
}

func TestWaitContention(t *testing.T) {
	// Two waiters, one token per second: the second one must go back to
	// sleep after the first grabs the token, not take a token that isn't there.
	clk := newFakeClock()
	l := New(1, 1, clk)
	l.Allow()

	done := make(chan error, 2)
	for range 2 {
		go func() { done <- l.Wait(context.Background()) }()
	}
	clk.BlockUntil(t, 2)
	clk.Advance(time.Second)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Wait = %v, want nil", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("neither waiter returned after a token was refilled")
	}
	clk.BlockUntil(t, 1) // the loser must go back to sleep on the clock
	select {
	case <-done:
		t.Fatal("both waiters returned after only one token was refilled")
	default:
	}
	if got := l.Tokens(); got < -1e-9 {
		t.Fatalf("Tokens() = %v: went negative", got)
	}
	clk.Advance(time.Second)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Wait = %v, want nil", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("second waiter did not return after the next refill")
	}
}

func TestConcurrentAllow(t *testing.T) {
	clk := newFakeClock()
	l := New(1, 100, clk)
	var ok atomic.Int32
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			for range 50 {
				if l.Allow() {
					ok.Add(1)
				}
			}
		})
	}
	wg.Wait()
	if got := ok.Load(); got != 100 {
		t.Fatalf("500 concurrent Allow() calls on a bucket of 100: %d succeeded, want exactly 100", got)
	}
}

func TestNewValidates(t *testing.T) {
	for _, tc := range []struct {
		rate  float64
		burst int
	}{{0, 1}, {-1, 1}, {1, 0}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("New(%v, %d, nil) did not panic", tc.rate, tc.burst)
				}
			}()
			New(tc.rate, tc.burst, nil)
		}()
	}
	if l := New(1, 1, nil); l.clock != SystemClock {
		t.Errorf("New with a nil clock should use SystemClock")
	}
}
