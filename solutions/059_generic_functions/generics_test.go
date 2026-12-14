package generics

import (
	"slices"
	"strconv"
	"testing"
)

func TestReverse(t *testing.T) {
	in := []int{1, 2, 3, 4}
	got := Reverse(in)
	if want := []int{4, 3, 2, 1}; !slices.Equal(got, want) {
		t.Errorf("Reverse(%v) = %v, want %v", in, got, want)
	}
	if !slices.Equal(in, []int{1, 2, 3, 4}) {
		t.Errorf("Reverse modified its input: now %v", in)
	}
	words := Reverse([]string{"go", "is", "fun"})
	if want := []string{"fun", "is", "go"}; !slices.Equal(words, want) {
		t.Errorf("Reverse(strings) = %v, want %v", words, want)
	}
	if got := Reverse([]float64(nil)); len(got) != 0 {
		t.Errorf("Reverse(nil) = %v, want empty", got)
	}
}

func TestFirst(t *testing.T) {
	if got, ok := First([]int{7, 8}); got != 7 || !ok {
		t.Errorf("First([7 8]) = %d, %v; want 7, true", got, ok)
	}
	if got, ok := First([]string{}); got != "" || ok {
		t.Errorf("First([]string{}) = %q, %v; want \"\", false", got, ok)
	}
	if got, ok := First([]*int(nil)); got != nil || ok {
		t.Errorf("First([]*int(nil)) = %v, %v; want nil, false", got, ok)
	}
	// Explicit instantiation gives you an ordinary, non-generic function value.
	firstFloat := First[float64]
	if got, ok := firstFloat([]float64{2.5}); got != 2.5 || !ok {
		t.Errorf("First[float64]([2.5]) = %v, %v; want 2.5, true", got, ok)
	}
}

func TestMapSlice(t *testing.T) {
	strs := MapSlice([]int{1, 20, 300}, strconv.Itoa)
	if want := []string{"1", "20", "300"}; !slices.Equal(strs, want) {
		t.Errorf("MapSlice(ints, strconv.Itoa) = %q, want %q", strs, want)
	}
	lens := MapSlice([]string{"a", "bcd", ""}, func(s string) int { return len(s) })
	if want := []int{1, 3, 0}; !slices.Equal(lens, want) {
		t.Errorf("MapSlice(strings, len) = %v, want %v", lens, want)
	}
}
