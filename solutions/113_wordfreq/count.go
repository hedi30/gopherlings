package main

import (
	"bufio"
	"io"
	"strings"
	"unicode"
)

// isWordRune reports whether r can be part of a word: letters, digits and
// apostrophes (so that "didn't" stays one word).
func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '\''
}

// Count reads all of r and counts its words.
//
// A word is a maximal run of letters, digits and apostrophes. Leading and
// trailing apostrophes are trimmed ("'Twas" -> "twas"), words are compared
// case-insensitively (stored lowercased), and anything that is empty after
// trimming is skipped. Count returns the per-word counts, the total number of
// words, and any read error.
func Count(r io.Reader) (counts map[string]int, total int, err error) {
	counts = make(map[string]int)
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		for _, w := range strings.FieldsFunc(sc.Text(), func(r rune) bool { return !isWordRune(r) }) {
			w = strings.Trim(w, "'")
			if w == "" {
				continue
			}
			counts[strings.ToLower(w)]++
			total++
		}
	}
	return counts, total, sc.Err()
}
