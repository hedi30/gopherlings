// Quiz 2: a word-frequency counter, the "hello world" of text processing.
// It uses maps, slices, sorting, the strings package, strings.Builder and
// strconv.
//
// One new tool: slices.SortFunc sorts with your own comparison function.
// It returns a negative number if a sorts before b, positive if after, and
// zero if they are equal (like Rust's Ordering). cmp.Compare does that for
// any ordered type, and cmp.Or returns its first non-zero argument, which
// makes tie-breakers easy:
//
//	slices.SortFunc(people, func(a, b Person) int {
//		return cmp.Or(
//			cmp.Compare(a.Last, b.Last),   // by last name...
//			cmp.Compare(a.First, b.First), // ...then by first name
//		)
//	})
//
// To sort in DESCENDING order, swap the arguments: cmp.Compare(b.X, a.X).
//
// There are five bugs hidden in this file. wordcount_test.go is the spec.

package wordcount

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Count returns how often each word appears in text. Words are separated
// by any whitespace, compared case-insensitively (the keys are lower
// case), and stripped of leading and trailing punctuation from the set
// .,;:!?"'() - tokens that are nothing but punctuation are ignored.
func Count(text string) map[string]int {
	counts := make(map[string]int)
	for _, w := range strings.Fields(text) {
		w = strings.ToLower(strings.Trim(w, `.,;:!?"'()`))
		if w == "" {
			continue
		}
		counts[w]++
	}
	return counts
}

// Top returns the n most frequent words, most frequent first. Words with
// the same count are sorted alphabetically. If there are fewer than n
// words, it returns all of them.
func Top(counts map[string]int, n int) []string {
	words := slices.Collect(maps.Keys(counts))
	slices.SortFunc(words, func(a, b string) int {
		return cmp.Or(
			cmp.Compare(counts[b], counts[a]),
			cmp.Compare(a, b),
		)
	})
	if len(words) > n {
		words = words[:n]
	}
	return words
}

// Report counts the words in text and renders the top n, one per line, as
// "word: count\n".
func Report(text string, n int) string {
	counts := Count(text)
	var b strings.Builder
	for _, w := range Top(counts, n) {
		b.WriteString(w)
		b.WriteString(": ")
		b.WriteString(strconv.Itoa(counts[w]))
		b.WriteByte('\n')
	}
	return b.String()
}
