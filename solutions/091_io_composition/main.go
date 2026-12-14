// Go's whole I/O world is built on two tiny interfaces from package io:
//
//	type Reader interface { Read(p []byte) (n int, err error) }
//	type Writer interface { Write(p []byte) (n int, err error) }
//
// Files, network connections, bytes.Buffer, HTTP bodies, gzip streams,
// hashes... they all speak Reader/Writer, so they snap together like LEGO
// (think Rust's Read/Write traits, or Zig's reader/writer interfaces):
//
//	io.Copy(dst, src)       // pump everything from a Reader into a Writer
//	io.LimitReader(r, n)    // a Reader that reports EOF after n bytes
//	io.TeeReader(r, w)      // a Reader that also writes what it reads to w
//	io.MultiWriter(w1, w2)  // a Writer that writes to all of them
//
// Careful with io.Copy: the DESTINATION comes first, like `dst = src`.
//
// Writing your own Writer? Two traps:
//   - Write must return len(p) (and a nil error) when it consumed everything.
//     Return less and io.Copy gives up with io.ErrShortWrite.
//   - A method that changes its receiver needs a pointer receiver. With a
//     value receiver it updates a copy, and Go will not warn you (Rust's
//     &mut self would have).
//
// Make the program print the first three lines of the proverbs, then how many
// lines went through the counter and how many bytes were captured on the side.

package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

const proverbs = `Don't communicate by sharing memory;
share memory by communicating.
Clear is better than clever.
A little copying is better than a little dependency.
`

// firstThree is the length in bytes of the first three lines.
const firstThree = 97

// lineCounter is an io.Writer that counts the newlines written to it.
type lineCounter struct {
	lines int
}

func (c *lineCounter) Write(p []byte) (int, error) {
	c.lines += bytes.Count(p, []byte("\n"))
	return len(p), nil
}

func main() {
	src := strings.NewReader(proverbs)
	var captured bytes.Buffer
	counter := &lineCounter{}

	// TODO: only the first three lines (firstThree bytes) should go through.
	r := io.TeeReader(io.LimitReader(src, firstThree), &captured)
	w := io.MultiWriter(os.Stdout, counter)

	if _, err := io.Copy(w, r); err != nil {
		fmt.Println("copy failed:", err)
		return
	}
	fmt.Println("lines:", counter.lines)
	fmt.Println("captured bytes:", captured.Len())
}
