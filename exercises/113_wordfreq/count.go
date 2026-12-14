package main

import (
	"io"
)

// isWordRune reports whether r can be part of a word: letters, digits and
// apostrophes (so that "didn't" stays one word).
func isWordRune(r rune) bool {
	// TODO: unicode has what you need.
	panic("TODO")
}

// Count reads all of r and counts its words.
//
// A word is a maximal run of letters, digits and apostrophes. Leading and
// trailing apostrophes are trimmed ("'Twas" -> "twas"), words are compared
// case-insensitively (stored lowercased), and anything that is empty after
// trimming is skipped. Count returns the per-word counts, the total number of
// words, and any read error.
func Count(r io.Reader) (counts map[string]int, total int, err error) {
	// TODO: read line by line (bufio.Scanner), split each line into words,
	// normalize them, and count. Don't forget the scanner's error.
	panic("TODO")
}
