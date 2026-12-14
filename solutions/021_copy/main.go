// The built-in copy(dst, src) copies elements from src into dst and returns
// how many it copied: the MINIMUM of len(dst) and len(src). It never grows
// dst. Note the order: destination first, like memcpy (and like Zig's
// @memcpy(dest, source)).
//
//	dst := make([]int, 2)
//	n := copy(dst, []int{7, 8, 9}) // n == 2, dst == [7 8]
//
// So copying into a nil or empty slice copies nothing at all - silently.
// Give dst a length first, usually with make([]T, len(src)).
//
// copy handles overlapping slices correctly (like memmove), so it is also
// the tool for shifting elements around inside one slice. The slices
// package (slices.Clone, slices.Insert, slices.Delete...) wraps the common
// cases for you; under the hood they use exactly these tricks.
//
// Fix the first two blocks so the program prints the expected output.

package main

import "fmt"

func main() {
	src := []int{1, 2, 3, 4, 5}

	// 1. A full, independent copy.
	dst := make([]int, len(src))
	n := copy(dst, src)
	dst[0] = 99
	fmt.Println("copied", n, "->", dst, "src still", src)

	// 2. Only the first two elements.
	head := make([]int, 2)
	copy(head, src)
	fmt.Println("head:", head)

	// 3. Insert 0 at index 2 by shifting the tail one step to the right.
	s := []int{1, 2, 3, 4, 5}
	s = append(s, 0)   // grow by one (the value does not matter)
	copy(s[3:], s[2:]) // overlapping copy: shifts 3, 4, 5 right
	s[2] = 0
	fmt.Println("inserted:", s)
}
