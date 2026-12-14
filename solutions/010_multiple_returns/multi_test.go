package multi

import "testing"

func TestMinMax(t *testing.T) {
	tests := []struct{ a, b, c, lo, hi int }{
		{1, 2, 3, 1, 3},
		{3, 2, 1, 1, 3},
		{2, 3, 1, 1, 3},
		{5, 5, 5, 5, 5},
		{-4, 10, 0, -4, 10},
	}
	for _, tt := range tests {
		lo, hi := MinMax(tt.a, tt.b, tt.c)
		if lo != tt.lo || hi != tt.hi {
			t.Errorf("MinMax(%d, %d, %d) = %d, %d; want %d, %d", tt.a, tt.b, tt.c, lo, hi, tt.lo, tt.hi)
		}
	}
}

func TestSafeDiv(t *testing.T) {
	if q, ok := SafeDiv(7, 2); q != 3 || !ok {
		t.Errorf("SafeDiv(7, 2) = %d, %t; want 3, true", q, ok)
	}
	if q, ok := SafeDiv(-9, 3); q != -3 || !ok {
		t.Errorf("SafeDiv(-9, 3) = %d, %t; want -3, true", q, ok)
	}
	if q, ok := SafeDiv(7, 0); q != 0 || ok {
		t.Errorf("SafeDiv(7, 0) = %d, %t; want 0, false", q, ok)
	}
}

func TestFib(t *testing.T) {
	want := []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34, 55}
	for n, w := range want {
		if got := Fib(n); got != w {
			t.Errorf("Fib(%d) = %d, want %d", n, got, w)
		}
	}
}
