// An interface is a set of method signatures:
//
//	type Shape interface {
//		Area() float64
//		Name() string
//	}
//
// Here is the big difference from Rust traits: there is no
// `impl Shape for Square`. A type satisfies an interface IMPLICITLY, just
// by having all the methods with the exact signatures. Square never
// mentions Shape anywhere. This is "structural typing" (duck typing that
// the compiler checks).
//
// Why it matters: a package can declare an interface for what it NEEDS,
// and types from other packages, written years earlier, can satisfy it.
//
// A variable of interface type can hold any value that satisfies it. So a
// []Shape can mix squares and circles, and calling s.Area() runs the right
// method for each one. That is polymorphism, roughly Rust's Vec<Box<dyn Shape>>.
//
// Circle almost satisfies Shape. Read the compiler error carefully (it
// says exactly what is missing or wrong) and fix Circle.

package main

import (
	"fmt"
	"math"
)

// Shape is anything with an area and a name.
type Shape interface {
	Area() float64
	Name() string
}

// Square is a square with sides of length Side.
type Square struct {
	Side float64
}

func (s Square) Area() float64 { return s.Side * s.Side }
func (s Square) Name() string  { return "square" }

// Circle is a circle with radius R.
type Circle struct {
	R float64
}

func (c Circle) Area() float32 { return math.Pi * float32(c.R*c.R) }

// TODO: Circle needs a Name too. It should return "circle".

func main() {
	shapes := []Shape{Square{Side: 2}, Circle{R: 1}, Square{Side: 0.5}}

	total := 0.0
	for _, s := range shapes {
		fmt.Printf("%s %.2f\n", s.Name(), s.Area())
		total += s.Area()
	}
	fmt.Printf("total %.2f\n", total)
}
