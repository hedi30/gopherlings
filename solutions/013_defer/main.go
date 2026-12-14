// defer schedules a function call to run when the surrounding FUNCTION
// returns - however it returns: normally, through an early return, or
// while panicking. It is Go's cousin of Zig's defer:
//
//	f, err := os.Open(name)
//	if err != nil {
//		return err
//	}
//	defer f.Close() // right next to the Open, so you can't forget it
//
// Two rules to remember:
//
//  1. Deferred calls run in LIFO order: the last one deferred runs first,
//     like a stack. So "set up A, defer undo A, set up B, defer undo B"
//     tears down B before A - exactly what you want.
//
//  2. The ARGUMENTS of a deferred call are evaluated right away, when the
//     defer statement runs, not later when the call happens:
//
//	x := 1
//	defer fmt.Println("x is", x) // will print 1...
//	x = 2                        // ...even though x changed afterwards
//
//     A deferred closure, defer func() { ... }(), reads variables when it
//     RUNS instead, so it sees their final values.
//
// Unlike Zig, defer is function-scoped, not block-scoped: a defer inside a
// loop body runs when the whole function returns, not after each iteration.
//
// Fix both functions so the program prints the expected output.

package main

import "fmt"

func visitOffice() {
	fmt.Println("unlock door")
	defer fmt.Println("lock door")

	fmt.Println("turn on lights")
	defer fmt.Println("turn off lights")

	fmt.Println("working")
}

func countdown() {
	n := 3
	defer func() {
		fmt.Println("final n:", n)
	}()
	for n > 0 {
		n--
	}
}

func main() {
	visitOffice()
	countdown()
}
