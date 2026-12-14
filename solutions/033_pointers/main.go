// Pointers! If you know Rust references or Zig pointers you are at home:
//
//	x := 41
//	p := &x    // p has type *int and points at x
//	*p = 42    // write through the pointer: x is now 42
//	var q *int // zero value of a pointer is nil
//
// What Go does NOT have:
//   - pointer arithmetic. p++ or p+1 are compile errors (unsafe aside).
//   - a -> operator. For a pointer to a struct, g.Age just works: Go
//     dereferences for you. (*g).Age is the same thing, just noisier.
//   - lifetimes. Returning &local from a function is fine; the compiler
//     moves it to the heap ("escape analysis") and the GC frees it.
//
// The big rule: Go passes EVERYTHING by value. Calling f(g) with a struct
// copies the whole struct, and changes inside f are made to the copy.
// If a function must modify the caller's value, pass a pointer.
//
// Two things are broken below: an attempt at pointer arithmetic, and a
// birthday that never seems to happen. Fix both.

package main

import "fmt"

// Gopher is a member of the Go community.
type Gopher struct {
	Name string
	Age  int
}

// birthday should make the caller's gopher one year older.
func birthday(g *Gopher) {
	g.Age++
}

func main() {
	x := 41
	p := &x
	*p++ // we want to increment x through p
	fmt.Println("x =", x)

	var np *int
	fmt.Println("nil pointer?", np == nil)

	g := Gopher{Name: "Gordon", Age: 13}
	birthday(&g)
	fmt.Println(g.Name, "is", g.Age)
}
