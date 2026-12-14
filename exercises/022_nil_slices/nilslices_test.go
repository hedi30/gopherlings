package nilslices

import "testing"

func TestIsEmpty(t *testing.T) {
	tests := []struct {
		desc string
		s    []int
		want bool
	}{
		{"nil", nil, true},
		{"[]int{}", []int{}, true},
		{"make([]int, 0, 5)", make([]int, 0, 5), true},
		{"[]int{1}", []int{1}, false},
	}
	for _, tt := range tests {
		if got := IsEmpty(tt.s); got != tt.want {
			t.Errorf("IsEmpty(%s) = %t, want %t", tt.desc, got, tt.want)
		}
	}
}

func TestEvensJSON(t *testing.T) {
	tests := []struct {
		in   []int
		want string
	}{
		{[]int{1, 2, 3, 4}, "[2,4]"},
		{[]int{1, 3, 5}, "[]"},
		{nil, "[]"},
	}
	for _, tt := range tests {
		if got := EvensJSON(tt.in); got != tt.want {
			t.Errorf("EvensJSON(%v) = %s, want %s", tt.in, got, tt.want)
		}
	}
}
