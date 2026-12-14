package constraints

import (
	"maps"
	"testing"
)

type point struct{ X, Y int }

type score int

func TestIndex(t *testing.T) {
	if got := Index([]string{"a", "b", "c"}, "c"); got != 2 {
		t.Errorf(`Index([a b c], "c") = %d, want 2`, got)
	}
	if got := Index([]int{1, 2}, 9); got != -1 {
		t.Errorf("Index([1 2], 9) = %d, want -1", got)
	}
	pts := []point{{0, 0}, {1, 2}, {1, 2}}
	if got := Index(pts, point{1, 2}); got != 1 {
		t.Errorf("Index(points, {1 2}) = %d, want 1", got)
	}
}

func TestCounts(t *testing.T) {
	got := Counts([]string{"go", "zig", "go", "rust", "go"})
	want := map[string]int{"go": 3, "zig": 1, "rust": 1}
	if !maps.Equal(got, want) {
		t.Errorf("Counts(words) = %v, want %v", got, want)
	}
	pts := Counts([]point{{1, 1}, {1, 1}, {2, 2}})
	if pts[point{1, 1}] != 2 || pts[point{2, 2}] != 1 || len(pts) != 2 {
		t.Errorf("Counts(points) = %v, want map[{1 1}:2 {2 2}:1]", pts)
	}
}

func TestLargest(t *testing.T) {
	if got, ok := Largest([]int{3, 9, -2, 9, 4}); got != 9 || !ok {
		t.Errorf("Largest(ints) = %d, %v; want 9, true", got, ok)
	}
	if got, ok := Largest([]string{"pear", "apple", "zucchini", "fig"}); got != "zucchini" || !ok {
		t.Errorf("Largest(strings) = %q, %v; want \"zucchini\", true", got, ok)
	}
	if got, ok := Largest([]float64{-1.5, -0.5}); got != -0.5 || !ok {
		t.Errorf("Largest(floats) = %v, %v; want -0.5, true", got, ok)
	}
	if got, ok := Largest([]score{10, 70, 30}); got != 70 || !ok {
		t.Errorf("Largest(scores) = %v, %v; want 70, true", got, ok)
	}
	if got, ok := Largest([]int{}); got != 0 || ok {
		t.Errorf("Largest(empty) = %d, %v; want 0, false", got, ok)
	}
}
