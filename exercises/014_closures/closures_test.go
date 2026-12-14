package closures

import (
	"slices"
	"testing"
)

func TestMultiplyBy(t *testing.T) {
	triple := MultiplyBy(3)
	if triple == nil {
		t.Fatal("MultiplyBy(3) returned a nil function")
	}
	if got := triple(7); got != 21 {
		t.Errorf("MultiplyBy(3)(7) = %d, want 21", got)
	}
	if got := MultiplyBy(-2)(5); got != -10 {
		t.Errorf("MultiplyBy(-2)(5) = %d, want -10", got)
	}
	got := Map([]int{1, 2, 3}, MultiplyBy(10))
	if want := []int{10, 20, 30}; !slices.Equal(got, want) {
		t.Errorf("Map([1 2 3], MultiplyBy(10)) = %v, want %v", got, want)
	}
}

func TestAccumulator(t *testing.T) {
	acc := Accumulator(10)
	for i, step := range []struct{ add, want int }{{5, 15}, {1, 16}, {-6, 10}} {
		if got := acc(step.add); got != step.want {
			t.Errorf("call #%d: acc(%d) = %d, want %d", i+1, step.add, got, step.want)
		}
	}

	// Two accumulators must not share their totals.
	a, b := Accumulator(0), Accumulator(100)
	a(1)
	b(1)
	if got := a(1); got != 2 {
		t.Errorf("second accumulator changed the first one: a(1) = %d, want 2", got)
	}
	if got := b(1); got != 102 {
		t.Errorf("b(1) = %d, want 102", got)
	}
}
