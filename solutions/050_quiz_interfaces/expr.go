// QUIZ TIME! A tiny arithmetic expression tree, built entirely from
// interfaces.
//
//	Add{L: Num(2), R: Mul{L: Num(3), R: Num(4)}}   // 2 + 3*4
//
// Every node satisfies Expr: it can Eval itself and print itself (String,
// which also makes it a fmt.Stringer). CountNums walks the tree with a
// type switch, and SortByValue sorts expressions by what they evaluate to.
//
// There are five bugs. The compile-time assertions will point you at some
// of them, and the tests at the rest. Everything you need was in 041-049:
// method sets, exact method names, type switches that bind a variable,
// and comparison functions for slices.SortFunc.

package expr

import (
	"cmp"
	"slices"
	"strconv"
)

// Expr is a node in an arithmetic expression tree.
type Expr interface {
	Eval() float64
	String() string
}

var (
	_ Expr = Num(0)
	_ Expr = Add{}
	_ Expr = Mul{}
	_ Expr = Neg{}
)

// Num is a constant.
type Num float64

func (n Num) Eval() float64 { return float64(n) }
func (n Num) String() string {
	return strconv.FormatFloat(float64(n), 'g', -1, 64)
}

// Add is L + R.
type Add struct{ L, R Expr }

func (a Add) Eval() float64  { return a.L.Eval() + a.R.Eval() }
func (a Add) String() string { return "(" + a.L.String() + " + " + a.R.String() + ")" }

// Mul is L * R.
type Mul struct{ L, R Expr }

func (m Mul) Eval() float64  { return m.L.Eval() * m.R.Eval() }
func (m Mul) String() string { return "(" + m.L.String() + " * " + m.R.String() + ")" }

// Neg is -X.
type Neg struct{ X Expr }

func (n Neg) Eval() float64  { return -n.X.Eval() }
func (n Neg) String() string { return "-" + n.X.String() }

// CountNums reports how many Num leaves e contains.
func CountNums(e Expr) int {
	switch e := e.(type) {
	case Num:
		return 1
	case Add:
		return CountNums(e.L) + CountNums(e.R)
	case Mul:
		return CountNums(e.L) + CountNums(e.R)
	case Neg:
		return CountNums(e.X)
	}
	return 0
}

// SortByValue sorts es by their value, smallest first.
func SortByValue(es []Expr) {
	slices.SortFunc(es, func(a, b Expr) int {
		return cmp.Compare(a.Eval(), b.Eval())
	})
}
