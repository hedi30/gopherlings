// Go documentation is just comments - no special syntax like /// or //!.
// A comment directly above a declaration (no blank line between) is its
// doc comment, and go doc / pkg.go.dev show it to your users.
//
// The conventions reviewers WILL ask you for:
//   - Every exported name has a doc comment.
//   - It is a full sentence that starts with the name itself:
//     "// Area returns ...", "// Circle is ...". ("A Circle is ..." and
//     "An X ..." are fine for types too.)
//   - The package gets one comment right above `package x`, starting with
//     "Package x ...". In a multi-file package, put it in exactly one file
//     (often doc.go).
//   - Unexported helpers may have comments, but don't need them.
//
// Extras: [Circle] in a doc comment becomes a link, an indented block
// becomes code, and a paragraph starting with "Deprecated: " marks an API
// as deprecated. Run `go doc -all ./exercises/105_doc_comments` to see the
// result.
//
// doc_test.go reads this file with go/parser and go/doc - the same packages
// that power `go doc` - and checks the conventions. Fix the docs.

// Package shapes computes areas and perimeters of simple geometric shapes.
package shapes

import "math"

// Shape is anything with an area and a perimeter.
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Circle is a circle with radius R.
type Circle struct {
	R float64
}

// Area returns the area of the circle.
func (c Circle) Area() float64 {
	return math.Pi * sq(c.R)
}

// Perimeter returns the circumference of the circle.
func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.R
}

// Rect is an axis-aligned rectangle of width W and height H.
type Rect struct {
	W, H float64
}

// NewSquare returns a Rect with equal sides.
func NewSquare(side float64) Rect {
	return Rect{W: side, H: side}
}

// Area returns the area of the rectangle.
func (r Rect) Area() float64 {
	return r.W * r.H
}

// Perimeter returns the length of the rectangle's outline.
func (r Rect) Perimeter() float64 {
	return 2 * (r.W + r.H)
}

// Total returns the sum of the areas of all shapes.
func Total(shapes ...Shape) float64 {
	sum := 0.0
	for _, s := range shapes {
		sum += s.Area()
	}
	return sum
}

func sq(x float64) float64 { return x * x }
