package pipeline

import (
	"iter"
	"slices"
	"strconv"
	"testing"
)

// counted wraps seq and counts how many values are pulled out of it.
func counted[T any](seq iter.Seq[T], pulls *int) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range seq {
			*pulls++
			if !yield(v) {
				return
			}
		}
	}
}

func isEven(n int) bool { return n%2 == 0 }

func TestMap(t *testing.T) {
	got := slices.Collect(Map(slices.Values([]int{1, 2, 3}), strconv.Itoa))
	if want := []string{"1", "2", "3"}; !slices.Equal(got, want) {
		t.Errorf("Map(Itoa) over [1 2 3] = %q, want %q", got, want)
	}
	for v := range Map(Naturals(), func(n int) int { return n * 10 }) {
		if v == 30 {
			break // Map must stop when its consumer does
		}
	}
}

func TestTake(t *testing.T) {
	pulls := 0
	got := slices.Collect(Take(counted(Naturals(), &pulls), 3))
	if !slices.Equal(got, []int{0, 1, 2}) {
		t.Errorf("Take(Naturals, 3) = %v, want [0 1 2]", got)
	}
	if pulls != 3 {
		t.Errorf("Take(Naturals, 3) pulled %d values from its input, want 3", pulls)
	}

	pulls = 0
	if got := slices.Collect(Take(counted(Naturals(), &pulls), 0)); len(got) != 0 || pulls != 0 {
		t.Errorf("Take(Naturals, 0) = %v after %d pulls, want [] after 0 pulls", got, pulls)
	}

	if got := slices.Collect(Take(slices.Values([]int{7, 8}), 5)); !slices.Equal(got, []int{7, 8}) {
		t.Errorf("Take([7 8], 5) = %v, want [7 8]", got)
	}
}

func TestPipeline(t *testing.T) {
	pulls := 0
	square := func(n int) int { return n * n }
	got := slices.Collect(Take(Map(Filter(counted(Naturals(), &pulls), isEven), square), 4))
	if want := []int{0, 4, 16, 36}; !slices.Equal(got, want) {
		t.Errorf("first 4 squares of even naturals = %v, want %v", got, want)
	}
	if pulls != 7 {
		t.Errorf("pipeline pulled %d naturals, want 7 (0..6)", pulls)
	}
}
