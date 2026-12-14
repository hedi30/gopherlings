// Iterators compose. An ADAPTER takes a Seq and returns a new Seq, doing
// no work until someone ranges over the result. Chain a few and you get a
// lazy pipeline, like Rust's .filter().map().take() - except Go spells it
// inside-out, because these are functions, not methods (methods can't
// have type parameters, remember?):
//
//	Take(Map(Filter(Naturals(), isEven), square), 3)
//
// Naturals() never ends! That's fine: nothing runs until the outer loop
// asks for a value, and Take stops after three. Laziness lets you work
// with infinite (or huge, or expensive) sources.
//
// Filter below is complete - use it as your model. The pattern for every
// adapter: return a func(yield), range over the input inside it, and pass
// values on with yield, returning as soon as yield says false.
//
// Your jobs:
//   - Write Map.
//   - Take has a sneaky bug: it pulls ONE MORE value from its input than it
//     passes on (and pulls one even for Take(seq, 0)). With Naturals that's
//     invisible, but if the source were reading from a socket, that extra
//     value would be lost forever. The test counts every pull.

package pipeline

import "iter"

// Naturals yields 0, 1, 2, 3, ... forever.
func Naturals() iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 0; ; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

// Filter yields only the values of seq for which keep returns true.
func Filter[T any](seq iter.Seq[T], keep func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

// Map yields f(v) for every value v of seq.
func Map[T, U any](seq iter.Seq[T], f func(T) U) iter.Seq[U] {
	return func(yield func(U) bool) {
		for v := range seq {
			if !yield(f(v)) {
				return
			}
		}
	}
}

// Take yields the first n values of seq (fewer if seq ends sooner),
// and never pulls more than n values from seq.
func Take[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return
		}
		i := 0
		for v := range seq {
			if !yield(v) {
				return
			}
			i++
			if i == n {
				return
			}
		}
	}
}
