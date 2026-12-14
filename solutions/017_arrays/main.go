// An array has a FIXED length, and the length is part of its type:
// [3]int and [4]int are two different, incompatible types.
//
//	var a [3]int                // [0 0 0]
//	b := [3]string{"x", "y", "z"}
//	c := [...]int{1, 2, 3, 4}   // ... lets the compiler count: a [4]int
//
// The big surprise for people coming from C: Go arrays are VALUES.
// Assigning an array, or passing it to a function, copies every element
// (just like arrays in Rust and Zig). And arrays of comparable elements
// can be compared with ==.
//
//	d := b      // a full copy
//	d[0] = "!"  // b is unchanged
//
// In everyday Go you will use slices (next exercise) far more than arrays,
// but slices are built on top of arrays, and arrays are handy as fixed-size
// values, e.g. map[[2]int]bool for a set of grid coordinates.
//
// double below only changes its own copy. Fix it (and its caller) so the
// program prints the expected output. Then fix the comparison.

package main

import "fmt"

// double returns a copy of a with every element doubled.
func double(a [3]int) [3]int {
	for i := range a { // range over an array (or slice) gives the indexes
		a[i] *= 2
	}
	return a
}

func main() {
	orig := [3]int{1, 2, 3}
	doubled := double(orig)
	fmt.Println("orig:", orig)
	fmt.Println("doubled:", doubled)

	backup := orig
	orig[0] = 100
	fmt.Println("orig now:", orig)
	fmt.Println("backup:", backup)
	fmt.Println("backup unchanged?", backup == [3]int{1, 2, 3})
	fmt.Println("len:", len(orig))
}
