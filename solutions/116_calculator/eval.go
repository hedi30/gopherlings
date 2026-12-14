package calc

import (
	"fmt"
	"math"
)

// Eval computes the value of n. Variables are looked up in env (which may be
// nil). Errors, all *Error:
//
//   - unknown variable: at the variable, `unknown variable "x"`
//   - "/" or "%" with a zero right-hand side: at the operator,
//     `division by zero`
//
// "%" is math.Mod and "^" is math.Pow.
func Eval(n Node, env map[string]float64) (float64, error) {
	switch n := n.(type) {
	case *Num:
		return n.Value, nil
	case *Var:
		v, ok := env[n.Name]
		if !ok {
			return 0, &Error{Pos: n.At, Msg: fmt.Sprintf("unknown variable %q", n.Name)}
		}
		return v, nil
	case *Unary:
		x, err := Eval(n.X, env)
		if err != nil {
			return 0, err
		}
		if n.Op == Minus {
			return -x, nil
		}
		return x, nil
	case *Binary:
		x, err := Eval(n.X, env)
		if err != nil {
			return 0, err
		}
		y, err := Eval(n.Y, env)
		if err != nil {
			return 0, err
		}
		switch n.Op {
		case Plus:
			return x + y, nil
		case Minus:
			return x - y, nil
		case Star:
			return x * y, nil
		case Slash, Percent:
			if y == 0 {
				return 0, &Error{Pos: n.At, Msg: "division by zero"}
			}
			if n.Op == Slash {
				return x / y, nil
			}
			return math.Mod(x, y), nil
		case Caret:
			return math.Pow(x, y), nil
		}
	}
	return 0, fmt.Errorf("calc: unknown node %T", n)
}

// Calc parses and evaluates src in one go.
func Calc(src string, env map[string]float64) (float64, error) {
	n, err := Parse(src)
	if err != nil {
		return 0, err
	}
	return Eval(n, env)
}
