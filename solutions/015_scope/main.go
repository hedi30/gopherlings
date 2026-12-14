// Two lessons about names and scope.
//
// 1. Exported names. main imports package greet (see greet/greet.go).
// From outside a package you can only use names that start with an
// UPPER-CASE letter. Read the comment in greet.go, then fix it.
//
// 2. Shadowing. := always declares NEW variables in the CURRENT block. In
// an inner block (the body of an if, for, switch...) it quietly creates a
// new variable that hides ("shadows") an outer one with the same name:
//
//	x := 1
//	if true {
//		x := 2 // a brand-new x that only exists inside these braces
//		fmt.Println(x) // 2
//	}
//	fmt.Println(x) // 1 - the outer x never changed
//
// This bites hardest with multi-value assignments like `v, err := f()`:
// you wanted to declare err but you also re-declared v. The compiler is
// happy, the program is wrong. (Linters such as staticcheck can warn you.)
//
// Make the program print the expected output.

package main

import (
	"fmt"

	"gopherlings/solutions/015_scope/greet"
)

// lookup checks that key is a known log level.
func lookup(key string) (string, bool) {
	switch key {
	case "debug", "info", "warn", "error":
		return key, true
	}
	return "", false
}

func main() {
	fmt.Println(greet.Hello("gopher"))

	level := "info"
	verbose := true
	if verbose {
		var ok bool
		level, ok = lookup("debug")
		if !ok {
			fmt.Println("unknown level")
			return
		}
		fmt.Println("switching to", level)
	}
	fmt.Println("level:", level)
}
