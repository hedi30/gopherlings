// Functions are values in Go. You can store them in variables, pass them
// as arguments and return them from other functions. Function types are
// written like the signature without a name: func(int) int.
//
//	square := func(x int) int { return x * x }
//	square(4) // 16
//
// A function literal that uses variables from the surrounding function is
// a CLOSURE. It captures those variables by reference - there is no `move`
// like in Rust, and no explicit context struct like in Zig. The garbage
// collector keeps a captured variable alive as long as the closure lives:
//
//	func makeGreeter(greeting string) func(string) string {
//		return func(name string) string {
//			return greeting + ", " + name // greeting is captured
//		}
//	}
//
// Each call of makeGreeter creates a new greeting variable, so every
// returned closure has its own private state.
//
// Fix Accumulator and implement MultiplyBy.

package closures

// Map returns a new slice with f applied to every element of xs.
func Map(xs []int, f func(int) int) []int {
	out := []int{}
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

// MultiplyBy returns a function that multiplies its argument by n.
func MultiplyBy(n int) func(int) int {
	return func(x int) int {
		return x * n
	}
}

// Accumulator returns a function that keeps a running total, starting at
// start. Each call adds its argument to the total and returns the new total:
//
//	acc := Accumulator(10)
//	acc(5) // 15
//	acc(1) // 16
func Accumulator(start int) func(int) int {
	total := start
	return func(x int) int {
		total += x
		return total
	}
}
