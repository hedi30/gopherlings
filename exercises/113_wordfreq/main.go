// Capstone time! ʕ•ᴥ•ʔ From here on, every exercise is a small but real
// project: several files, a README.md that reads like a mini spec, and a
// skeleton where the types and signatures are already in place. You fill in
// the bodies marked TODO. Take your time - these are 20 to 60 minutes each.
//
// First up: wordfreq, a classic Unix-style filter. It reads text on stdin,
// counts the words and prints the most frequent ones:
//
//	$ wordfreq -n 3 < book.txt
//	1042 words, 311 unique
//	  61 the
//	  40 and
//	  40 of
//
// A good command-line tool is a thin main around plain, testable functions:
// main parses flags and wires up os.Stdin/os.Stdout, while the real work
// happens in functions that take an io.Reader or return values. Read
// README.md for the full spec, then implement Count (count.go) and
// Top (rank.go). main is already done.
//
// The runner pipes a small text into your program and runs it as
// `wordfreq -n 5`.

package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	n := flag.Int("n", 10, "how many words to show (<= 0 means all)")
	flag.Parse()

	counts, total, err := Count(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "wordfreq:", err)
		os.Exit(1)
	}

	fmt.Printf("%d words, %d unique\n", total, len(counts))
	for _, wc := range Top(counts, *n) {
		fmt.Printf("%4d %s\n", wc.Count, wc.Word)
	}
}
