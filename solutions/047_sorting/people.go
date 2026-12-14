// Two ways to sort in Go.
//
// THE CLASSIC: package sort works on anything that satisfies sort.Interface:
//
//	type Interface interface {
//		Len() int
//		Less(i, j int) bool
//		Swap(i, j int)
//	}
//
// You define a named slice type, give it the three methods, and call
// sort.Sort(ByAge(people)). You'll see this in a LOT of existing code.
//
// THE MODERN WAY (Go 1.21+): package slices, using generics and a
// comparison function that returns negative, zero or positive, like Rust's
// sort_by with Ordering:
//
//	slices.SortFunc(people, func(a, b Person) int {
//		return cmp.Compare(a.Age, b.Age)
//	})
//
// cmp.Or returns its first non-zero argument, which makes "sort by X, then
// by Y" a one-liner. Prefer slices for new code. It is faster and shorter.
//
// ByAge is missing a method, and SortByAgeThenName doesn't break ties.

package people

import (
	"cmp"
	"slices"
	"strings"
)

// Person has a name and an age.
type Person struct {
	Name string
	Age  int
}

// ByAge sorts people by age using sort.Interface.
type ByAge []Person

func (a ByAge) Len() int           { return len(a) }
func (a ByAge) Less(i, j int) bool { return a[i].Age < a[j].Age }
func (a ByAge) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }

// SortByAgeThenName sorts ps by age, youngest first. People of the same
// age are sorted by name, alphabetically.
func SortByAgeThenName(ps []Person) {
	slices.SortFunc(ps, func(a, b Person) int {
		return cmp.Or(
			cmp.Compare(a.Age, b.Age),
			strings.Compare(a.Name, b.Name),
		)
	})
}
