// Reading input line by line is the job of bufio.Scanner:
//
//	sc := bufio.NewScanner(os.Stdin)   // any io.Reader works: files, sockets...
//	for sc.Scan() {                     // false at EOF (or on an error)
//		line := sc.Text()               // the line, WITHOUT the trailing "\n"
//	}
//	if err := sc.Err(); err != nil {    // Scan hides errors: always check after
//		...
//	}
//
// Scan() is like Rust's lines() iterator, but spelled as a loop condition.
// Other splitters exist: sc.Split(bufio.ScanWords) yields words instead.
// One gotcha for later: a single line longer than 64 KiB makes Scan fail
// with bufio.ErrTooLong - raise the limit with sc.Buffer(...) if you need to.
//
// This program reads a todo list from stdin (the runner feeds it one).
// Blank lines and lines starting with # must be skipped, and the stray
// spaces around each item must go. Fix it so it numbers every todo and
// prints a summary at the end.

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	n, words := 0, 0
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		n++
		words += len(strings.Fields(line))
		fmt.Printf("%d. %s\n", n, line)
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "reading stdin:", err)
		os.Exit(1)
	}
	fmt.Printf("%d todos, %d words\n", n, words)
}
