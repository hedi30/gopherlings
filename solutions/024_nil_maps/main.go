// A map's zero value is nil. A nil map acts like an empty map when you
// READ from it: lookups return zero values, len is 0, range does nothing.
// But WRITING to a nil map panics:
//
//	var m map[string]int
//	fmt.Println(m["x"]) // 0, fine
//	m["x"] = 1          // panic: assignment to entry in nil map
//
// Create a map before you write to it, with make or with a literal:
//
//	m := make(map[string]int)      // empty and ready to use
//	m := make(map[string]int, 100) // same, with a size hint
//	m := map[string]int{}          // a literal does the same
//
// This bites most often with maps inside structs, whose fields start out
// as zero values - i.e. nil maps.
//
// One more thing: a map value is a small handle to the hash table. Passing
// a map to a function does NOT copy the entries (unlike arrays!), so the
// function's writes are visible to the caller.
//
// Run the program, read the panic message, and fix it.

package main

import "fmt"

// countWords adds one to counts[w] for every word w.
func countWords(words []string, counts map[string]int) {
	for _, w := range words {
		counts[w]++
	}
}

func main() {
	var empty map[string]int
	fmt.Println("lookup in nil map:", empty["x"], "len:", len(empty))

	counts := make(map[string]int)
	countWords([]string{"go", "zig", "go", "rust", "go"}, counts)
	fmt.Println("go:", counts["go"], "zig:", counts["zig"], "rust:", counts["rust"], "c:", counts["c"])
	fmt.Println("distinct:", len(counts))
}
