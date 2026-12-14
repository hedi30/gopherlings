package pipeline

import (
	"slices"
	"testing"
	"time"
)

func TestMergeWaitsForAllInputs(t *testing.T) {
	empty := make(chan int)
	close(empty)
	busy := make(chan int) // still open: we have not sent anything yet

	out := Merge(empty, busy)

	// One input is finished, but the other is not. out must stay open.
	select {
	case v, ok := <-out:
		if !ok {
			t.Fatal("Merge closed its output while another input was still open")
		}
		t.Fatalf("Merge sent %d, but nothing was ever sent on its inputs", v)
	case <-time.After(50 * time.Millisecond):
		// good: nothing happened
	}

	go func() {
		for _, v := range []int{1, 2, 3} {
			busy <- v
		}
		close(busy)
	}()

	var got []int
	timeout := time.After(time.Second)
	for {
		select {
		case v, ok := <-out:
			if !ok {
				slices.Sort(got)
				if want := []int{1, 2, 3}; !slices.Equal(got, want) {
					t.Errorf("Merge forwarded %v, want %v", got, want)
				}
				return
			}
			got = append(got, v)
		case <-timeout:
			t.Fatalf("Merge never closed its output after all inputs closed (got %v)", got)
		}
	}
}

func TestMergeNoInputs(t *testing.T) {
	select {
	case _, ok := <-Merge():
		if ok {
			t.Fatal("Merge() with no inputs sent a value")
		}
	case <-time.After(time.Second):
		t.Fatal("Merge() with no inputs should close its output right away")
	}
}

func TestSumOfSquares(t *testing.T) {
	for _, workers := range []int{1, 2, 4, 8} {
		if got := SumOfSquares(100, workers); got != 338350 {
			t.Errorf("SumOfSquares(100, %d) = %d, want 338350", workers, got)
		}
	}
}
