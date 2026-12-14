// A variadic function accepts any number of trailing arguments of one type.
// Mark the last parameter with ...T:
//
//	func Sum(nums ...int) int { ... }
//
//	Sum()         // nums is an empty (nil) []int
//	Sum(1, 2, 3)  // nums is []int{1, 2, 3}
//
// Inside the function, nums is simply a slice ([]int). You've been using a
// variadic function all along: func Println(a ...any).
//
// Already have a slice? Spread it into the call with ... AFTER the argument:
//
//	xs := []int{1, 2, 3}
//	Sum(xs...)  // ok
//	Sum(xs)     // compile error: cannot use xs (type []int) as int
//
// This is also how one variadic function passes its arguments on to another.
// Only the LAST parameter may be variadic.
//
// Make the package compile and pass its tests.

package variadic

// Sum returns the sum of all its arguments (0 if there are none).
func Sum(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// Average returns the mean of its arguments, or 0 if there are none.
func Average(nums ...int) float64 {
	// TODO: what happens with no arguments? (float 0/0 does not panic...)
	return float64(Sum(nums)) / float64(len(nums))
}

// JoinWith joins parts with sep between them: JoinWith("-", "a", "b") is "a-b".
func JoinWith(sep string, parts ...string) string {
	out := ""
	for _, p := range parts {
		out += sep + p
	}
	return out
}
