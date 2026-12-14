package geometry

import (
	"math"
	"testing"
)

func TestTotalArea(t *testing.T) {
	got := TotalArea(&Circle{R: 1}, Square{Side: 2}, Square{Side: 3})
	want := math.Pi + 4 + 9
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("TotalArea = %v, want %v", got, want)
	}
}

func TestPerimeter(t *testing.T) {
	var s Shape = &Circle{R: 1}
	if got := s.Perimeter(); math.Abs(got-2*math.Pi) > 1e-9 {
		t.Errorf("Circle{R: 1}.Perimeter() = %v, want 2π", got)
	}
	s = Square{Side: 2.5}
	if got := s.Perimeter(); got != 10 {
		t.Errorf("Square{Side: 2.5}.Perimeter() = %v, want 10", got)
	}
}
