package closerange

import (
	"slices"
	"testing"
	"time"
)

// collect receives from ch until it is closed, giving up after one second.
func collect(t *testing.T, ch <-chan int) []int {
	t.Helper()
	var got []int
	timeout := time.After(time.Second)
	for {
		select {
		case v, ok := <-ch:
			if !ok {
				return got
			}
			got = append(got, v)
		case <-timeout:
			t.Fatalf("channel was never closed (received %v so far); a range loop over it would wait forever", got)
		}
	}
}

func TestCountdown(t *testing.T) {
	got := collect(t, Countdown(5))
	if want := []int{5, 4, 3, 2, 1}; !slices.Equal(got, want) {
		t.Errorf("Countdown(5) sent %v, want %v", got, want)
	}
	if got := collect(t, Countdown(0)); len(got) != 0 {
		t.Errorf("Countdown(0) sent %v, want nothing", got)
	}
}

func TestSum(t *testing.T) {
	ch := make(chan int) // unbuffered, like most channels in real code
	go func() {
		for _, v := range []int{3, 4, 5} {
			ch <- v
		}
		close(ch)
	}()
	if got := Sum(ch); got != 12 {
		t.Errorf("Sum(3, 4, 5) = %d, want 12", got)
	}
}

func TestSumCountdown(t *testing.T) {
	done := make(chan int, 1)
	go func() { done <- Sum(Countdown(100)) }()
	select {
	case got := <-done:
		if got != 5050 {
			t.Errorf("Sum(Countdown(100)) = %d, want 5050", got)
		}
	case <-time.After(time.Second):
		t.Fatal("Sum(Countdown(100)) did not return within a second")
	}
}
