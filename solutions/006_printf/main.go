// fmt.Println is fine for quick output, but real programs format with
// fmt.Printf (print), fmt.Sprintf (return a string) and fmt.Errorf (make an
// error). They take a format string with "verbs":
//
//	%v    the value in a default format       %+v  same, with struct field names
//	%d    an integer in base 10               %x   hexadecimal
//	%s    a string                            %q   a double-quoted, escaped string
//	%T    the TYPE of the value               %%   a literal percent sign
//	%f    a float; %6.2f = width 6, 2 decimals, padded with spaces on the left
//
// Printf does NOT add a newline: end the format with \n yourself.
//
// go vet (which the runner calls before every check) knows these verbs and
// complains about unknown ones, wrong argument counts, and Println calls
// that look like they wanted to be Printf.
//
// Replace every %? with the right verb, and fix the last line, so the
// output matches. Expected output is in the comments.

package main

import "fmt"

// point is a struct type: a group of named fields. More on these later.
type point struct {
	X, Y int
}

func main() {
	name := "gopher"
	age := 13
	p := point{X: 1, Y: 2}
	pi := 3.14159

	fmt.Printf("%s is %d years old\n", name, age) // gopher is 13 years old
	fmt.Printf("%+v\n", p)                        // {X:1 Y:2}
	fmt.Printf("%v\n", p)                         // {1 2}
	fmt.Printf("%q\n", name)                      // "gopher"
	fmt.Printf("%T %T %T\n", name, age, pi)       // string int float64
	fmt.Printf("%x\n", 255)                       // ff
	fmt.Printf("[%6.2f]\n", pi)                   // [  3.14]
	fmt.Printf("age: %d\n", age)                  // age: 13
}
