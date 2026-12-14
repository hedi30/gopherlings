package calc

import (
	"fmt"
	"strconv"
)

// Node is a node of the abstract syntax tree.
//
// String renders the tree fully parenthesised, which makes precedence
// visible: Parse("1+2*3") prints as "(1 + (2 * 3))".
type Node interface {
	Pos() int
	String() string
}

// Num is a number literal.
type Num struct {
	Value float64
	At    int
}

// Var is a variable reference.
type Var struct {
	Name string
	At   int
}

// Unary is a prefix operator: -X or +X.
type Unary struct {
	Op Kind // Plus or Minus
	X  Node
	At int // position of the operator
}

// Binary is an infix operator: X Op Y.
type Binary struct {
	Op   Kind // Plus, Minus, Star, Slash, Percent or Caret
	X, Y Node
	At   int // position of the operator
}

func (n *Num) Pos() int    { return n.At }
func (n *Var) Pos() int    { return n.At }
func (n *Unary) Pos() int  { return n.At }
func (n *Binary) Pos() int { return n.At }

func (n *Num) String() string   { return strconv.FormatFloat(n.Value, 'g', -1, 64) }
func (n *Var) String() string   { return n.Name }
func (n *Unary) String() string { return fmt.Sprintf("(%v%v)", n.Op, n.X) }
func (n *Binary) String() string {
	return fmt.Sprintf("(%v %v %v)", n.X, n.Op, n.Y)
}
