package timeouts

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"
)

type outcome struct {
	v   int
	err error
}

// within fails the test if f has not returned after a second.
func within(t *testing.T, f func() (int, error)) (int, error) {
	t.Helper()
	done := make(chan outcome, 1)
	go func() {
		v, err := f()
		done <- outcome{v, err}
	}()
	select {
	case o := <-done:
		return o.v, o.err
	case <-time.After(time.Second):
		t.Fatal("still waiting after a second: the timeout never fired")
		return 0, nil
	}
}

// waitForGoroutines waits until at most n goroutines are running.
func waitForGoroutines(t *testing.T, n int, what string) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for runtime.NumGoroutine() > n {
		if time.Now().After(deadline) {
			t.Fatalf("goroutine leak in %s: the worker goroutine is stuck forever trying to send its result", what)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestWithinTimesOutWithoutLeaking(t *testing.T) {
	baseline := runtime.NumGoroutine()
	gate := make(chan struct{})
	slow := func() int { <-gate; return 1 }

	_, err := within(t, func() (int, error) { return Within(20*time.Millisecond, slow) })
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("Within(slow work) error = %v, want ErrTimeout", err)
	}

	close(gate) // let the slow work finish now that nobody waits for it
	waitForGoroutines(t, baseline, "Within")
}

func TestAwaitDeadlineWithoutLeaking(t *testing.T) {
	baseline := runtime.NumGoroutine()
	gate := make(chan struct{})
	slow := func() int { <-gate; return 1 }

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := within(t, func() (int, error) { return Await(ctx, slow) })
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Await(ctx with 20ms deadline, slow work) error = %v, want context.DeadlineExceeded", err)
	}

	close(gate)
	waitForGoroutines(t, baseline, "Await")
}

func TestFastWork(t *testing.T) {
	v, err := within(t, func() (int, error) { return Within(time.Second, func() int { return 42 }) })
	if v != 42 || err != nil {
		t.Errorf("Within(1s, fast work) = %d, %v; want 42, nil", v, err)
	}
	v, err = within(t, func() (int, error) { return Await(context.Background(), func() int { return 7 }) })
	if v != 7 || err != nil {
		t.Errorf("Await(no deadline, fast work) = %d, %v; want 7, nil", v, err)
	}
}
