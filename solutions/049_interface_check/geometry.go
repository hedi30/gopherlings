// Implicit interfaces have a downside. If you MEAN for a type to satisfy
// an interface and get a method slightly wrong, nothing complains at the
// type. You only get an error far away, wherever the value is used as
// that interface (maybe in a different package, maybe only in a user's
// code).
//
// The idiom to fix this is a compile-time assertion, next to the type:
//
//	var _ Shape = (*Circle)(nil)  // *Circle must satisfy Shape
//	var _ Shape = Square{}        // Square (the value type) must too
//
// `_` discards the variable, and (*Circle)(nil) is a typed nil pointer, so
// this costs nothing at runtime. You'll find lines like these all over
// real Go projects (grep for `var _ `).
//
// One more rule, the reason behind "don't mix receivers" from 035: the
// METHOD SET of a value type T only contains value-receiver methods. *T
// has both kinds. So if Area has a pointer receiver, Square doesn't
// satisfy Shape, but *Square does.
//
// The assertions below fail. Read the errors and fix the TYPES (not the
// assertions).

package geometry

import "math"

// Shape is a closed 2D figure.
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Compile-time checks.
var (
	_ Shape = (*Circle)(nil)
	_ Shape = Square{}
)

// Circle is a circle with radius R.
type Circle struct {
	R float64
}

func (c *Circle) Area() float64      { return math.Pi * c.R * c.R }
func (c *Circle) Perimeter() float64 { return 2 * math.Pi * c.R }

// Square is a square with sides of length Side.
type Square struct {
	Side float64
}

func (s Square) Area() float64      { return s.Side * s.Side }
func (s Square) Perimeter() float64 { return 4 * s.Side }

// TotalArea sums the areas of shapes.
func TotalArea(shapes ...Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}
