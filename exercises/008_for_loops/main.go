// Go has exactly one loop keyword: for. It comes in several shapes:
//
//	for i := 0; i < 3; i++ { }     // classic three-part loop
//	for n < 100 { n *= 2 }         // "while" loop: just a condition
//	for { ... }                    // infinite loop, leave with break/return
//	for i := range 3 { }           // range over an int: i = 0, 1, 2 (Go 1.22+)
//	for i, v := range someSlice {} // range over a slice (index, value)
//
// break leaves the innermost loop, continue jumps to its next iteration.
//
// Since Go 1.22, every iteration gets a FRESH loop variable, so capturing i
// in a closure or goroutine is safe. (Before 1.22 this was the single most
// famous Go bug. You will still meet old code that does `i := i`.)
//
// Each of the four loops below is broken in a small way. Fix them so the
// program prints the expected output.

package main

import "fmt"

func main() {
	// 1. Classic loop: add up 1, 2, ..., 10.
	sum := 0
	for i := 1; i < 10; i++ {
		sum += i
	}
	fmt.Println("sum 1..10 =", sum) // 55

	// 2. "While" loop: double n until it reaches at least 100.
	n := 1
	for n > 100 {
		n *= 2
	}
	fmt.Println("first power of 2 >= 100:", n) // 128

	// 3. Infinite loop: count Collatz steps from 6 down to 1.
	//    (even: n/2, odd: 3n+1)
	steps := 0
	c := 6
	for {
		if c == 1 {
			// TODO: we're done, leave the loop
		}
		if c%2 == 0 {
			c /= 2
		} else {
			c = 3*c + 1
		}
		steps++
	}
	fmt.Println("collatz steps from 6:", steps) // 8

	// 4. Range over an int: collect the odd numbers below 10.
	line := "odd:"
	for i := range 10 {
		if i%2 == 0 {
			break
		}
		line += fmt.Sprint(" ", i)
	}
	fmt.Println(line) // odd: 1 3 5 7 9
}
