// Slices grow with the built-in append:
//
//	s = append(s, 4)         // add one element
//	s = append(s, 5, 6, 7)   // add several
//	s = append(s, other...)  // add a whole slice (spread it with ...)
//
// append RETURNS the updated slice and you must store it. When there is
// spare capacity, append writes into the existing backing array. When
// len == cap, it allocates a bigger array (roughly doubling), copies the
// elements over, and returns a slice of the NEW array. Since the result may
// be a different slice, calling append and ignoring the result is a
// compile error.
//
// make creates a slice with a length and, optionally, a capacity:
//
//	make([]int, 3)      // [0 0 0]  len 3, cap 3
//	make([]int, 0, 10)  // []       len 0, cap 10: 10 appends, no reallocation
//
// Classic mistake: make([]int, n) and THEN append. You get n zeros first,
// followed by your elements.
//
// Make the package compile and pass its tests.

package appending

// Squares returns [1, 4, 9, ..., n*n].
// It allocates exactly once: the result's capacity must be exactly n.
func Squares(n int) []int {
	out := make([]int, 0, n)
	for i := 1; i <= n; i++ {
		out = append(out, i*i)
	}
	return out
}

// Filter returns the elements of xs for which keep returns true, in order.
func Filter(xs []int, keep func(int) bool) []int {
	var out []int
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}
