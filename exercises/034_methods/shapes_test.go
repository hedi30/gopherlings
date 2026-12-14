package shapes

import "testing"

func TestRect(t *testing.T) {
	tests := []struct {
		r          Rect
		area, perm float64
	}{
		{Rect{W: 3, H: 4}, 12, 14},
		{Rect{W: 1, H: 1}, 1, 4},
		{Rect{W: 0, H: 5}, 0, 10},
	}
	for _, tt := range tests {
		if got := tt.r.Area(); got != tt.area {
			t.Errorf("%+v.Area() = %v, want %v", tt.r, got, tt.area)
		}
		if got := tt.r.Perimeter(); got != tt.perm {
			t.Errorf("%+v.Perimeter() = %v, want %v", tt.r, got, tt.perm)
		}
	}
}

func TestFahrenheit(t *testing.T) {
	tests := []struct {
		c    Celsius
		want float64
	}{
		{0, 32}, {100, 212}, {-40, -40}, {37, 98.6},
	}
	for _, tt := range tests {
		got := tt.c.Fahrenheit()
		if d := got - tt.want; d > 1e-9 || d < -1e-9 {
			t.Errorf("Celsius(%v).Fahrenheit() = %v, want %v", float64(tt.c), got, tt.want)
		}
	}
}
