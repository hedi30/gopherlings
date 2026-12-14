// A slice is a VIEW into an array. Under the hood it is a tiny struct:
// (pointer to the first element, length, capacity).
//
//	arr := [6]int{0, 10, 20, 30, 40, 50}
//	s := arr[1:4]  // elements 1, 2, 3 -> [10 20 30]   (hi is exclusive)
//	len(s) == 3    // how many elements the view shows
//	cap(s) == 5    // room from s's start to the END of the backing array
//
// Leave out a bound to get the default: s[:2] is s[0:2], s[2:] is
// s[2:len(s)], and s[:] is everything. A third index, s[lo:hi:max], also
// limits the capacity to max-lo.
//
// Slicing never copies anything. The new slice shares memory with the old
// one, so writing through one is visible through the other.
//
// A slice literal like []int{1, 2, 3} creates a hidden backing array for you.
//
// Rust: a bit like &mut [T] with a capacity attached. Zig: like []T plus a
// capacity.
//
// Fill in the slice expressions marked TODO so the program prints the
// expected output.

package main

import "fmt"

func main() {
	primes := []int{2, 3, 5, 7, 11, 13}

	firstThree := primes[0:0] // TODO: [2 3 5]
	lastTwo := primes[0:0]    // TODO: [11 13]
	middle := primes[0:0]     // TODO: [5 7]
	fmt.Println(firstThree, lastTwo, middle)
	fmt.Println("len/cap middle:", len(middle), cap(middle))

	capped := primes[0:0] // TODO: [5 7], but with a capacity of 2
	fmt.Println("len/cap capped:", len(capped), cap(capped))

	middle[0] = 500 // writes into primes' backing array!
	fmt.Println("primes:", primes)
}
