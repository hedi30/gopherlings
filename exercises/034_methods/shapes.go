// A method is a function with a RECEIVER: an extra parameter written
// before the name. Where Rust puts methods in an `impl Rect { ... }` block,
// Go writes each one at the top level:
//
//	func (r Rect) Area() float64 { return r.W * r.H }
//	//    ^^^^^^ receiver: r is the Rect the method was called on
//
//	r := Rect{W: 2, H: 3}
//	r.Area() // 6
//
// You can define methods on ANY named type declared in your package, not
// just structs:
//
//	type Celsius float64
//	func (c Celsius) Kelvin() float64 { return float64(c) + 273.15 }
//
// (You cannot add methods to types from other packages, such as int or
// time.Duration. Declare your own named type instead.)
//
// The tests call r.Area(), r.Perimeter() and c.Fahrenheit(). Turn Area into
// a method, fix Perimeter, and write Fahrenheit.

package shapes

// Rect is a rectangle with width W and height H.
type Rect struct {
	W, H float64
}

// Area returns the area of r.
// TODO: make this a method on Rect.
func Area(r Rect) float64 {
	return r.W * r.H
}

// Perimeter returns the length of the border of r.
func (r Rect) Perimeter() float64 {
	return r.W + r.H
}

// Celsius is a temperature in degrees Celsius.
type Celsius float64

// TODO: write the method Fahrenheit, which converts c to degrees
// Fahrenheit (F = C*9/5 + 32) and returns a float64.
