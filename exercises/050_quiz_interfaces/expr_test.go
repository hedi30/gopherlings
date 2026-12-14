package expr

import (
	"fmt"
	"slices"
	"testing"
)

func TestEvalAndString(t *testing.T) {
	tests := []struct {
		e    Expr
		val  float64
		text string
	}{
		{Num(2.5), 2.5, "2.5"},
		{Add{L: Num(2), R: Mul{L: Num(3), R: Num(4)}}, 14, "(2 + (3 * 4))"},
		{Neg{X: Add{L: Num(1), R: Num(1)}}, -2, "-(1 + 1)"},
		{Mul{L: Neg{X: Num(3)}, R: Num(0.5)}, -1.5, "(-3 * 0.5)"},
	}
	for _, tt := range tests {
		if got := tt.e.Eval(); got != tt.val {
			t.Errorf("%s: Eval() = %v, want %v", tt.text, got, tt.val)
		}
		if got := fmt.Sprint(tt.e); got != tt.text {
			t.Errorf("fmt.Sprint(expr) = %q, want %q", got, tt.text)
		}
	}
}

func TestCountNums(t *testing.T) {
	tests := []struct {
		e    Expr
		want int
	}{
		{Num(1), 1},
		{Add{L: Num(1), R: Mul{L: Num(2), R: Num(3)}}, 3},
		{Neg{X: Num(7)}, 1},
		{Add{L: Neg{X: Num(1)}, R: Neg{X: Mul{L: Num(2), R: Num(3)}}}, 3},
	}
	for _, tt := range tests {
		if got := CountNums(tt.e); got != tt.want {
			t.Errorf("CountNums(%s) = %d, want %d", tt.e, got, tt.want)
		}
	}
}

func TestSortByValue(t *testing.T) {
	es := []Expr{Num(10), Num(9), Add{L: Num(1), R: Num(1)}, Neg{X: Num(4)}}
	SortByValue(es)
	var got []float64
	for _, e := range es {
		got = append(got, e.Eval())
	}
	if want := []float64{-4, 2, 9, 10}; !slices.Equal(got, want) {
		t.Errorf("values after SortByValue = %v, want %v", got, want)
	}
}
