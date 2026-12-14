// Map iteration order in Go is unspecified and deliberately RANDOMIZED:
// run `for k, v := range m` twice and you may well get two different
// orders. The Go team did this on purpose, so nobody can come to rely on it.
//
// When output must be deterministic (tests, CLI output, reports, diffs),
// iterate over SORTED keys instead.
//
// Since Go 1.23 there are iterators. A function like maps.Keys(m) does not
// return a slice: it returns an iter.Seq[K], a sequence you can range over
// with a single variable:
//
//	for k := range maps.Keys(m) { ... }   // still random order!
//
// To sort, you need a slice. slices.Collect(seq) gathers a sequence into a
// new slice, and slices.Sorted(seq) gathers it AND sorts it in one go.
//
// Older code (you'll read a lot of it) does the same thing by hand:
//
//	keys := make([]string, 0, len(m))
//	for k := range m {
//		keys = append(keys, k)
//	}
//	sort.Strings(keys) // or slices.Sort(keys)
//
// Make the program compile and print the planets in alphabetical order.

package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	moons := map[string]int{
		"mercury": 0, "venus": 0, "earth": 1, "mars": 2,
		"jupiter": 95, "saturn": 146, "uranus": 28, "neptune": 16,
	}

	keys := maps.Keys(moons)
	slices.Sort(keys)
	for _, k := range keys {
		fmt.Printf("%s: %d\n", k, moons[k])
	}

	// Summing does not care about order, so ranging directly is fine here.
	total := 0
	for n := range maps.Values(moons) {
		total += n
	}
	fmt.Println("total moons:", total)
}
