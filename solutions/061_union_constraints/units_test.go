package units

import (
	"fmt"
	"testing"
)

func TestSumPlainTypes(t *testing.T) {
	if got := Sum([]int{1, 2, 3}); got != 6 {
		t.Errorf("Sum([1 2 3]) = %d, want 6", got)
	}
	if got := Sum([]float32{0.5, 0.25}); got != 0.75 {
		t.Errorf("Sum([0.5 0.25]) = %v, want 0.75", got)
	}
}

func TestSumNamedTypes(t *testing.T) {
	temps := []Celsius{20.5, 21.5}
	var got Celsius = Sum(temps) // the result keeps the named type...
	if s := fmt.Sprint(got); s != "42.0°C" {
		t.Errorf("Sum(%v) prints as %q, want %q", temps, s, "42.0°C") // ...and its methods
	}
	if got := Sum([]Meters{100, 250}); got != 350 {
		t.Errorf("Sum([100 250] meters) = %d, want 350", got)
	}
}

func TestAverage(t *testing.T) {
	if got := Average([]float64{1, 2, 4}); got != 7.0/3 {
		t.Errorf("Average([1 2 4]) = %v, want %v", got, 7.0/3)
	}
	if got := Average([]Meters{10, 15}); got != 12 {
		t.Errorf("Average([10 15] meters) = %d, want 12 (integer division)", got)
	}
	if got := Average([]Celsius{18, 22}); got != 20 {
		t.Errorf("Average([18 22] celsius) = %v, want 20.0°C", got)
	}
	if got := Average([]int{}); got != 0 {
		t.Errorf("Average(empty ints) = %d, want 0", got)
	}
	if got := Average([]Celsius(nil)); got != 0 {
		t.Errorf("Average(nil celsius) = %v, want 0 (not NaN!)", got)
	}
}
