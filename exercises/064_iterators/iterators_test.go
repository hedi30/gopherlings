package iterators

import (
	"slices"
	"testing"
)

func TestCountdown(t *testing.T) {
	if got := slices.Collect(Countdown(4)); !slices.Equal(got, []int{4, 3, 2, 1}) {
		t.Errorf("Countdown(4) yields %v, want [4 3 2 1]", got)
	}
	if got := slices.Collect(Countdown(0)); len(got) != 0 {
		t.Errorf("Countdown(0) yields %v, want nothing", got)
	}
}

func TestCountdownBreak(t *testing.T) {
	var seen []int
	for v := range Countdown(10) {
		seen = append(seen, v)
		if v == 8 {
			break // yield returns false here: Countdown must stop
		}
	}
	if !slices.Equal(seen, []int{10, 9, 8}) {
		t.Errorf("breaking at 8 saw %v, want [10 9 8]", seen)
	}
}

func TestSum(t *testing.T) {
	if got := Sum(Countdown(4)); got != 10 {
		t.Errorf("Sum(Countdown(4)) = %d, want 10", got)
	}
	if got := Sum(slices.Values([]int{5, -2, 7})); got != 10 {
		t.Errorf("Sum(Values([5 -2 7])) = %d, want 10", got)
	}
	if got := Sum(Countdown(0)); got != 0 {
		t.Errorf("Sum(Countdown(0)) = %d, want 0", got)
	}
}
