// Generics! (Go 1.18+.) A function can take TYPE PARAMETERS, written in
// square brackets before the ordinary parameters:
//
//	func Last[T any](s []T) T { return s[len(s)-1] }
//
//	Last([]int{1, 2, 3})          // T is inferred: int
//	Last[string]([]string{"a"})   // or spelled out explicitly
//
// `any` is the CONSTRAINT: "T may be any type at all" (any is just an alias
// for interface{}). Several type parameters are separated by commas:
// `func Zip[A, B any](...)`.
//
// Rustaceans: think `fn last<T>(s: &[T]) -> T` - minus trait bounds, which
// come in the next exercise. Zig folks: this is NOT comptime. Type
// parameters can only be types, never values, and there is no type-level
// code running at compile time.
//
// A classic puzzle: how do you return "nothing" of type T? `nil` only works
// for pointers, slices, maps, channels, funcs and interfaces - and T might
// be int! Every type has a zero value, so declare one:
//
//	var zero T
//
// Three things to fix below: a missing type parameter list, a `nil` that
// can't be a T, and a function that uses a type parameter it never declared.

package generics

// Reverse returns a NEW slice with the elements of s in reverse order.
// It must not modify s.
func Reverse[T any](s []T) []T {
	out := make([]T, 0, len(s))
	for i := len(s) - 1; i >= 0; i-- {
		out = append(out, s[i])
	}
	return out
}

// First returns the first element of s and true, or the zero value of T
// and false if s is empty.
func First[T any](s []T) (T, bool) {
	if len(s) == 0 {
		var zero T
		return zero, false
	}
	return s[0], true
}

// MapSlice returns a new slice holding f(x) for every x in s.
// The result can have a different element type than the input!
func MapSlice[T, U any](s []T, f func(T) U) []U {
	out := make([]U, 0, len(s))
	for _, x := range s {
		out = append(out, f(x))
	}
	return out
}
