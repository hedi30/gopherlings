// Slices that share a backing array see each other's writes - they are
// just windows onto the same memory. Combine that with append and you get
// Go's most famous slice gotcha.
//
// If a slice still has spare capacity, append does not allocate: it writes
// INTO the shared backing array, just past the slice's end.
//
//	base := make([]int, 2, 10) // len 2, cap 10
//	a := append(base, 1)       // writes slot 2 of base's array
//	b := append(base, 2)       // writes the SAME slot 2
//	fmt.Println(a[2])          // 2 (!) - a and b share it
//
// Whether append reallocates depends on capacity, so this bug can hide in
// small tests and only appear in production.
//
// The same thing happens with the "delete element i" idiom
// append(s[:i], s[i+1:]...): it shifts the elements of s itself, in place.
//
// Ways out when you must not touch the caller's memory:
//   - copy first: slices.Clone(s) returns a fresh copy you own
//   - build a new slice with make, then append or copy into it
//   - a full slice expression s[:len(s):len(s)] has no spare capacity, so
//     the next append is forced to allocate a new array
//
// Rule of thumb for APIs: a function that returns a NEW slice built from
// the caller's slice must not scribble over the caller's backing array.
//
// Both functions below break that rule. Fix them.

package aliasing

import "slices"

// WithItem returns a new slice holding list's elements followed by item.
// list and its backing array must not be modified, so two calls on the
// same list give independent results.
func WithItem(list []string, item string) []string {
	out := slices.Clone(list)
	return append(out, item)
}

// Without returns a new slice holding list's elements except the one at
// index i. list itself must not be modified.
func Without(list []string, i int) []string {
	out := make([]string, 0, len(list)-1)
	out = append(out, list[:i]...)
	return append(out, list[i+1:]...)
}
