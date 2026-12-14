// A Go function can return several values, and real Go code uses this
// constantly:
//
//	func divmod(a, b int) (int, int) {
//		return a / b, a % b
//	}
//
//	q, r := divmod(7, 2)  // 3, 1
//	q, _ := divmod(7, 2)  // the blank identifier _ throws a value away
//
// The caller must receive ALL of them: `q := divmod(7, 2)` does not compile.
// (Rust and Zig would return a tuple or a struct. Go has no tuples, just this.)
//
// By far the most common shapes are (value, error) and (value, ok bool):
//
//	v, ok := lookup(key)
//	if !ok {
//		...
//	}
//
// Multiple ASSIGNMENT works the same way: all right-hand sides are
// evaluated first, then assigned. So swapping needs no temp variable:
//
//	a, b = b, a
//
// Make the package compile and pass its tests.

package multi

// MinMax returns the smallest and the largest of a, b and c, in that order.
func MinMax(a, b, c int) (int, int) {
	lo, hi := a, a
	for _, v := range []int{b, c} {
		if v < lo {
			lo = v
		}
		if v > hi {
			hi = v
		}
	}
	return lo, hi
}

// SafeDiv returns a / b and true, or 0 and false if b is zero
// (instead of panicking with "integer divide by zero").
func SafeDiv(a, b int) (int, bool) {
	if b == 0 {
		return 0, false
	}
	return a / b, true
}

// Fib returns the n-th Fibonacci number: Fib(0) == 0, Fib(1) == 1,
// Fib(n) == Fib(n-1) + Fib(n-2).
func Fib(n int) int {
	a, b := 0, 1
	for range n {
		a, b = b, a+b
	}
	return a
}
