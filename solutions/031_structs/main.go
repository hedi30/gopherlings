// Structs are Go's way of grouping data. There are no classes - a struct
// is just a bundle of named fields (like a Rust `struct` or a Zig `struct`
// without the methods inside it):
//
//	type Point struct {
//		X, Y int // fields of the same type can share a line
//	}
//
// You build a value with a "composite literal":
//
//	p := Point{X: 1, Y: 2} // keyed: clear, order-independent, preferred
//	q := Point{1, 2}       // positional: must list EVERY field, in order
//	r := Point{X: 1}       // keyed fields you leave out get their zero value
//	var z Point            // all fields zero: {0 0}
//
// You cannot mix the two styles in one literal. Real Go code almost always
// uses keyed literals: they keep compiling when someone adds a field.
//
// Capitalization matters: X is exported (visible to other packages), x is
// not. And Go is case-sensitive, so p.x is not p.X.
//
// Fix the three literals/field accesses in main so the program compiles
// and prints what it should.

package main

import "fmt"

// Point is a position on a grid.
type Point struct {
	X, Y int
}

// Gopher is a member of the Go community.
type Gopher struct {
	Name  string
	Age   int
	Admin bool
}

func main() {
	p := Point{X: 3, Y: 4}
	fmt.Println(p.X, p.Y)

	// The zero value of a struct has every field set to its zero value.
	var zero Gopher
	fmt.Printf("%q %d %t\n", zero.Name, zero.Age, zero.Admin)

	g := Gopher{Name: "Gordon", Age: 13}
	g.Admin = true

	// %+v prints field names too. Handy for debugging.
	fmt.Printf("%+v\n", g)
}
