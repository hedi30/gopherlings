package variadic

import (
	"math"
	"testing"
)

func TestSum(t *testing.T) {
	if got := Sum(); got != 0 {
		t.Errorf("Sum() = %d, want 0", got)
	}
	if got := Sum(1, 2, 3); got != 6 {
		t.Errorf("Sum(1, 2, 3) = %d, want 6", got)
	}
	xs := []int{4, 5, 6}
	if got := Sum(xs...); got != 15 {
		t.Errorf("Sum(%v...) = %d, want 15", xs, got)
	}
}

func TestAverage(t *testing.T) {
	if got := Average(); got != 0 || math.IsNaN(got) {
		t.Errorf("Average() = %v, want 0", got)
	}
	if got := Average(1, 2); got != 1.5 {
		t.Errorf("Average(1, 2) = %v, want 1.5", got)
	}
	if got := Average(10, 20, 30, 40); got != 25 {
		t.Errorf("Average(10, 20, 30, 40) = %v, want 25", got)
	}
}

func TestJoinWith(t *testing.T) {
	tests := []struct {
		sep   string
		parts []string
		want  string
	}{
		{"-", nil, ""},
		{", ", []string{"a"}, "a"},
		{", ", []string{"a", "b", "c"}, "a, b, c"},
		{"", []string{"go", "pher"}, "gopher"},
	}
	for _, tt := range tests {
		if got := JoinWith(tt.sep, tt.parts...); got != tt.want {
			t.Errorf("JoinWith(%q, %q...) = %q, want %q", tt.sep, tt.parts, got, tt.want)
		}
	}
}
