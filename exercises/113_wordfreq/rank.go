package main

// WordCount is one row of the report.
type WordCount struct {
	Word  string
	Count int
}

// Top returns the n most frequent words, most frequent first. Words with the
// same count are sorted alphabetically (plain string order), so the output is
// the same on every run - remember that map iteration order is random!
// If n <= 0 or n is larger than the number of distinct words, all words are
// returned.
func Top(counts map[string]int, n int) []WordCount {
	// TODO: collect into a slice, sort it, truncate it.
	panic("TODO")
}
