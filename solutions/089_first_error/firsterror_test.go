package firsterror

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// waitWithin runs g.Wait but fails the test if it has not returned after a second.
func waitWithin(t *testing.T, g *Group) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- g.Wait() }()
	select {
	case err := <-done:
		return err
	case <-time.After(time.Second):
		t.Fatal("Wait did not return within a second: were the other tasks cancelled?")
		return nil
	}
}

func TestAllSucceed(t *testing.T) {
	g, ctx := WithContext(context.Background())
	results := make([]int, 10)
	for i := range results {
		g.Go(func() error {
			results[i] = i * 10
			return nil
		})
	}
	if err := waitWithin(t, g); err != nil {
		t.Fatalf("Wait() = %v, want nil", err)
	}
	for i, r := range results {
		if r != i*10 {
			t.Errorf("results[%d] = %d, want %d", i, r, i*10)
		}
	}
	if ctx.Err() == nil {
		t.Error("the group's context should be cancelled once Wait returns")
	}
}

func TestFirstErrorCancelsOthers(t *testing.T) {
	errBoom := errors.New("boom")
	g, ctx := WithContext(context.Background())

	for range 5 {
		g.Go(func() error {
			<-ctx.Done() // a slow task that only stops when cancelled
			return ctx.Err()
		})
	}
	g.Go(func() error { return errBoom })

	err := waitWithin(t, g)
	if !errors.Is(err, errBoom) {
		t.Fatalf("Wait() = %v, want the first error (boom), not a later one", err)
	}
	if cause := context.Cause(ctx); !errors.Is(cause, errBoom) {
		t.Errorf("context.Cause(ctx) = %v, want boom", cause)
	}
}

func TestManyFailures(t *testing.T) {
	g, ctx := WithContext(context.Background())
	start := make(chan struct{})
	for i := range 20 {
		g.Go(func() error {
			<-start
			return fmt.Errorf("task %d failed", i)
		})
	}
	close(start) // all 20 fail at about the same time
	err := waitWithin(t, g)
	if err == nil {
		t.Fatal("Wait() = nil, want one of the task errors")
	}
	if cause := context.Cause(ctx); cause != err {
		t.Errorf("Wait() = %q but context.Cause(ctx) = %q; both should be the first error", err, cause)
	}
}
