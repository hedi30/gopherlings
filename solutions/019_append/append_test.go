package appending

import (
	"slices"
	"testing"
)

func TestSquares(t *testing.T) {
	got := Squares(5)
	want := []int{1, 4, 9, 16, 25}
	if !slices.Equal(got, want) {
		t.Fatalf("Squares(5) = %v, want %v", got, want)
	}
	if cap(got) != 5 {
		t.Errorf("cap(Squares(5)) = %d, want 5 (preallocate with make)", cap(got))
	}
	if got := Squares(0); len(got) != 0 {
		t.Errorf("Squares(0) = %v, want []", got)
	}
}

func TestFilter(t *testing.T) {
	even := func(n int) bool { return n%2 == 0 }
	got := Filter([]int{1, 2, 3, 4, 5, 6}, even)
	if want := []int{2, 4, 6}; !slices.Equal(got, want) {
		t.Errorf("Filter([1..6], even) = %v, want %v", got, want)
	}
	got = Filter([]int{1, 3}, even)
	if len(got) != 0 {
		t.Errorf("Filter([1 3], even) = %v, want []", got)
	}
}
