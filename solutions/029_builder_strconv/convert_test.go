package convert

import "testing"

func TestSumList(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{"1,2,3", 6},
		{"1,2, 3", 6},
		{" 10 , -4 ", 6},
		{"42", 42},
	}
	for _, tt := range tests {
		got, err := SumList(tt.in)
		if err != nil || got != tt.want {
			t.Errorf("SumList(%q) = %d, %v; want %d, nil", tt.in, got, err, tt.want)
		}
	}
	for _, bad := range []string{"1,x,3", "", "1,,2", "3.5"} {
		got, err := SumList(bad)
		if err == nil || got != 0 {
			t.Errorf("SumList(%q) = %d, %v; want 0 and an error", bad, got, err)
		}
	}
}

func TestEquation(t *testing.T) {
	tests := []struct {
		in   []int
		want string
	}{
		{[]int{1, 2, 3}, "1+2+3=6"},
		{[]int{65}, "65=65"},
		{[]int{5, -2}, "5+-2=3"},
		{[]int{100, 200}, "100+200=300"},
		{nil, "=0"},
	}
	for _, tt := range tests {
		if got := Equation(tt.in...); got != tt.want {
			t.Errorf("Equation(%v...) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
