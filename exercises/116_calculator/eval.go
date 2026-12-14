package calc

// Eval computes the value of n. Variables are looked up in env (which may be
// nil). Errors, all *Error:
//
//   - unknown variable: at the variable, `unknown variable "x"`
//   - "/" or "%" with a zero right-hand side: at the operator,
//     `division by zero`
//
// "%" is math.Mod and "^" is math.Pow.
func Eval(n Node, env map[string]float64) (float64, error) {
	// TODO: type switch: switch n := n.(type) { case *Num: ... }
	panic("TODO")
}

// Calc parses and evaluates src in one go.
func Calc(src string, env map[string]float64) (float64, error) {
	n, err := Parse(src)
	if err != nil {
		return 0, err
	}
	return Eval(n, env)
}
