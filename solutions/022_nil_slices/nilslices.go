// A slice's zero value is nil: no backing array, len 0, cap 0.
//
//	var a []int    // nil
//	b := []int{}   // empty, but NOT nil
//	a == nil       // true
//	b == nil       // false
//
// Almost everything treats the two the same way: len, cap, range and
// append all work fine on a nil slice. So idiomatic Go simply writes
// `var out []T` and appends; no need to "initialize" anything. And it
// checks for emptiness with len(s) == 0, never with s == nil.
//
// Where the difference DOES show: encoding/json encodes a nil slice as
// `null`, and an empty one as `[]`. If a JavaScript client then does
// data.length on null... boom. So API code sometimes wants a non-nil,
// empty slice on purpose.
//
// Fix both functions so they do what their doc comments say.

package nilslices

import "encoding/json"

// IsEmpty reports whether s has no elements.
func IsEmpty(s []int) bool {
	return len(s) == 0
}

// EvensJSON returns the even numbers of xs as a JSON array, like "[2,4]".
// With no even numbers it returns "[]" - never "null".
func EvensJSON(xs []int) string {
	out := []int{}
	for _, x := range xs {
		if x%2 == 0 {
			out = append(out, x)
		}
	}
	b, err := json.Marshal(out)
	if err != nil {
		return ""
	}
	return string(b)
}
