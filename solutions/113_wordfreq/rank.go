package main

import (
	"cmp"
	"slices"
)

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
	all := make([]WordCount, 0, len(counts))
	for w, c := range counts {
		all = append(all, WordCount{Word: w, Count: c})
	}
	slices.SortFunc(all, func(a, b WordCount) int {
		if c := cmp.Compare(b.Count, a.Count); c != 0 {
			return c
		}
		return cmp.Compare(a.Word, b.Word)
	})
	if n > 0 && n < len(all) {
		all = all[:n]
	}
	return all
}
