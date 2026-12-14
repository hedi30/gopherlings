// Before generics, every Go program had its own hand-written "contains"
// loop. Now the standard library has generic helpers in packages slices
// and maps. A tour of the ones you'll meet in every codebase:
//
//	slices.Contains(s, v)   slices.Index(s, v)    slices.Equal(a, b)
//	slices.Sort(s)          slices.SortFunc(s, cmpFn)   // sort IN PLACE
//	slices.Clone(s)         slices.Compact(s)     slices.Reverse(s)
//	slices.Max(s)           slices.BinarySearch(sorted, v)
//
//	maps.Clone(m)  maps.Copy(dst, src)  maps.Equal(a, b)  maps.DeleteFunc(m, f)
//
// Some return ITERATORS (you'll write your own in the next exercise):
//
//	maps.Keys(m), maps.Values(m)    an iter.Seq: a stream of values
//	maps.All(m), slices.All(s)      an iter.Seq2: a stream of pairs
//	slices.Sorted(seq)              collects a Seq into a sorted slice
//	slices.Collect(seq)             collects a Seq into a slice
//	maps.Collect(seq2)              collects a Seq2 into a map
//
// Traps:
//   - slices.Compact only removes CONSECUTIVE duplicates: [1 2 1] stays.
//   - Sort, Compact and Reverse work in place, on the caller's backing
//     array. If a function promises not to touch its input, Clone first.
//   - Map iteration order is random. Never return keys unsorted.
//
// Fix the four functions so the tests pass. Each one needs only a line or
// two of standard library calls.

package inventory

import (
	"maps"
	"slices"
)

// HasRole reports whether role is one of roles.
func HasRole(roles []string, role string) bool {
	return slices.Contains(roles, role)
}

// Unique returns the distinct values of xs in ascending order.
// It must not modify xs.
func Unique(xs []int) []int {
	out := slices.Clone(xs)
	slices.Sort(out)
	return slices.Compact(out)
}

// SortedKeys returns the keys of m in ascending order.
func SortedKeys(m map[string]int) []string {
	return slices.Sorted(maps.Keys(m))
}

// ByPosition returns a map from each index of names to the name there.
// Hint: slices.All gives you (index, value) pairs...
func ByPosition(names []string) map[int]string {
	return maps.Collect(slices.All(names))
}
