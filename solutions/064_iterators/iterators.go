// Since Go 1.23 you can `range` over a FUNCTION. Package iter names the
// shapes:
//
//	type Seq[V any]     func(yield func(V) bool)
//	type Seq2[K, V any] func(yield func(K, V) bool)
//
// An iterator is a function that PUSHES values into the loop body by
// calling yield. The compiler turns the body of your for loop into the
// yield function:
//
//	func Squares(n int) iter.Seq[int] {
//		return func(yield func(int) bool) {
//			for i := range n {
//				if !yield(i * i) {
//					return // the loop said stop
//				}
//			}
//		}
//	}
//
//	for sq := range Squares(4) { fmt.Println(sq) } // 0 1 4 9
//
// yield returns false when the loop body is done early (break, return,
// panic...). Then the iterator MUST stop and must not call yield again -
// if it does, the runtime panics with "range function continued iteration
// after function for loop body returned false".
//
// Rust has `impl Iterator` with a pull-style next(); Go's iterators are
// push-style, like internal iteration. (iter.Pull converts if you need
// next(), but you rarely do.) slices.Values(s) turns a slice into a Seq and
// slices.Collect(seq) turns a Seq back into a slice.
//
// Fix Countdown's yield signature and make it respect yield's answer.
// Then write Sum with a range-over-func loop.

package iterators

import "iter"

// Countdown yields n, n-1, ..., 1. It yields nothing if n < 1.
func Countdown(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := n; i > 0; i-- {
			if !yield(i) {
				return
			}
		}
	}
}

// Sum returns the total of every value seq produces.
func Sum(seq iter.Seq[int]) int {
	total := 0
	for v := range seq {
		total += v
	}
	return total
}
