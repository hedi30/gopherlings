// A constraint can also be an interface that lists types - a UNION:
//
//	type Integer interface {
//		int | int8 | int16 | int32 | int64
//	}
//
// "T must be one of exactly these types." Now + - * / and < are allowed on
// T, because every type in the list supports them.
//
// Exactly, as in EXACTLY: a named type like
//
//	type Celsius float64
//
// is a different type from float64, so it is not in the list above. To say
// "float64 or anything whose UNDERLYING type is float64", put a tilde in
// front: ~float64. That's how cmp.Ordered is written, and why it accepts
// your own `type Score int`.
//
// Two more things that trip people up:
//   - An interface with a union is a constraint ONLY. `var n Number` is a
//     compile error. (Rust has no direct equivalent; Zig would just check
//     @typeInfo at comptime.)
//   - Inside a generic function, untyped constants convert to T, but
//     variables don't: `sum / len(xs)` mixes T with int. Convert: T(len(xs)).
//     And integer division by zero panics, while float division gives NaN.
//
// The tests use Celsius and Meters. Make them compile and pass.

package units

import "fmt"

// Number is any integer or floating-point type.
type Number interface {
	~int | ~int32 | ~int64 | ~float32 | ~float64
}

// Sum adds up xs. The result has the same type as the elements.
func Sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

// Average returns the mean of xs, or 0 if xs is empty.
// (For integer types the result is truncated, like any integer division.)
func Average[T Number](xs []T) T {
	if len(xs) == 0 {
		return 0
	}
	return Sum(xs) / T(len(xs))
}

// Celsius is a temperature. Its underlying type is float64.
type Celsius float64

func (c Celsius) String() string { return fmt.Sprintf("%.1f°C", float64(c)) }

// Meters is a distance. Its underlying type is int.
type Meters int
