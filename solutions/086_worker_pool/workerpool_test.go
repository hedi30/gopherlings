package workerpool

import (
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

// mapWithin runs Map but fails the test if it has not returned after a second.
func mapWithin(t *testing.T, inputs []int, workers int, f func(int) int) []int {
	t.Helper()
	done := make(chan []int, 1)
	go func() { done <- Map(inputs, workers, f) }()
	select {
	case got := <-done:
		return got
	case <-time.After(time.Second):
		t.Fatalf("Map(%d inputs, %d workers) did not return within a second: deadlock?", len(inputs), workers)
		return nil
	}
}

func square(x int) int { return x * x }

func TestMapInOrder(t *testing.T) {
	var inputs, want []int
	for i := range 50 {
		inputs = append(inputs, i)
		want = append(want, i*i)
	}
	if got := mapWithin(t, inputs, 4, square); !slices.Equal(got, want) {
		t.Errorf("Map(0..49, 4 workers, square) = %v, want %v", got, want)
	}
}

func TestMapEmpty(t *testing.T) {
	if got := mapWithin(t, nil, 3, square); len(got) != 0 {
		t.Errorf("Map(nil) = %v, want empty", got)
	}
}

// The first `workers` calls of f wait until all of them are running at the
// same time. That only works if Map really runs `workers` goroutines.
func TestMapUsesAllWorkers(t *testing.T) {
	const workers = 4
	var started atomic.Int32
	allIn := make(chan struct{})
	f := func(x int) int {
		n := started.Add(1)
		if n == workers {
			close(allIn)
		}
		if n <= workers {
			<-allIn
		}
		return x + 1
	}
	inputs := []int{10, 20, 30, 40, 50, 60, 70, 80, 90}
	want := []int{11, 21, 31, 41, 51, 61, 71, 81, 91}
	if got := mapWithin(t, inputs, workers, f); !slices.Equal(got, want) {
		t.Errorf("Map(%v, +1) = %v, want %v", inputs, got, want)
	}
}

func TestMapBounded(t *testing.T) {
	const workers = 3
	var inFlight, peak atomic.Int32
	f := func(x int) int {
		n := inFlight.Add(1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		runtime.Gosched()
		inFlight.Add(-1)
		return x
	}
	inputs := make([]int, 200)
	mapWithin(t, inputs, workers, f)
	if p := peak.Load(); p > workers {
		t.Errorf("%d calls of f ran at the same time, want at most %d workers", p, workers)
	}
}
