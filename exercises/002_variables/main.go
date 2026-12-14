// Go has two ways to declare variables:
//
//	var name string = "Ada"   // full form: keyword, name, type, value
//	var age = 36              // the type can be inferred from the value
//	city := "London"          // short form, only allowed inside functions
//
// A variable declared without a value gets its type's "zero value":
// 0 for numbers, "" for strings, false for bools, nil for pointers & co.
//
// Go is strict: an unused local variable is a compile error, not a warning.
//
// Make this program compile and print what it is supposed to print.

package main

import "fmt"

func main() {
	var language = "Go"
	year = 2009
	var released bool

	fmt.Println(language, "was released in", year)
	fmt.Println("released:", released)
}
