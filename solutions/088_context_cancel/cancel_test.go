package cancel

import (
	"context"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestFirstNDoesNotLeak(t *testing.T) {
	baseline := runtime.NumGoroutine()

	if got, want := FirstN(5), []int{1, 2, 3, 4, 5}; !slices.Equal(got, want) {
		t.Fatalf("FirstN(5) = %v, want %v", got, want)
	}

	// Once FirstN has returned, the Naturals goroutine must wind down.
	deadline := time.Now().Add(time.Second)
	for runtime.NumGoroutine() > baseline {
		if time.Now().After(deadline) {
			t.Fatal("goroutine leak: the Naturals goroutine is still running after FirstN returned")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestNaturalsClosesOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := Naturals(ctx)

	for want := 1; want <= 3; want++ {
		if got := <-ch; got != want {
			t.Fatalf("value #%d from Naturals = %d, want %d", want, got, want)
		}
	}
	cancel()

	// A select may still pick the send a few times after cancel (both cases
	// are ready), but very soon the channel must be closed.
	extra := 0
	timeout := time.After(time.Second)
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return // closed: the goroutine has finished
			}
			extra++
			if extra > 1000 {
				t.Fatal("Naturals kept sending more than 1000 values after cancel; is it watching ctx.Done()?")
			}
		case <-timeout:
			t.Fatal("Naturals' channel was not closed within a second of cancel")
		}
	}
}
