// With `any`, you can't do much with a T: store it, pass it around, return
// it. You can't even compare two of them! To use an operator, the
// constraint has to promise that every allowed type supports it.
//
//	comparable   - types that support == and != (and so can be map keys):
//	               numbers, strings, bools, pointers, channels, arrays and
//	               structs of comparable things... but NOT slices, maps, funcs.
//	cmp.Ordered  - types that support < <= > >=: integers, floats, strings
//	               (and named types built on them). Lives in package cmp.
//
// Any interface can be a constraint, too: `[T fmt.Stringer]` lets you call
// v.String(). That is Go's version of a Rust trait bound `T: Display`.
//
// Gotchas worth knowing:
//   - comparable also admits interface types like `any`; comparing two
//     interfaces that hold slices compiles fine and PANICS at run time.
//   - float NaN != NaN, so Index(xs, math.NaN()) never finds anything.
//   - Go 1.21 added built-in min and max, and cmp.Compare for sorting.
//
// Every function below is declared with the weakest constraint, `any`, and
// therefore does not compile. Give each one the constraint it really needs -
// no more. (The tests use a struct type too, so think about which
// constraint a struct can satisfy.) Don't forget the import you'll need.

package constraints

import "cmp"

// Index returns the index of the first element of s equal to v, or -1.
func Index[T comparable](s []T, v T) int {
	for i, x := range s {
		if x == v {
			return i
		}
	}
	return -1
}

// Counts reports how many times each distinct value appears in s.
func Counts[T comparable](s []T) map[T]int {
	counts := make(map[T]int)
	for _, x := range s {
		counts[x]++
	}
	return counts
}

// Largest returns the largest element of s and true,
// or the zero value and false if s is empty.
func Largest[T cmp.Ordered](s []T) (T, bool) {
	var best T
	if len(s) == 0 {
		return best, false
	}
	best = s[0]
	for _, x := range s[1:] {
		if x > best {
			best = x
		}
	}
	return best, true
}
