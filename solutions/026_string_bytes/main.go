// A Go string is an immutable sequence of BYTES. Usually those bytes are
// UTF-8 text, but nothing enforces it (Rust's str guarantees UTF-8; Go's
// string does not - it is closer to Zig's []const u8).
//
//	s := "héllo"
//	len(s)     // 6: the number of BYTES - é takes two
//	s[0]       // 104: indexing gives a byte (uint8), not a character
//	s[1:3]     // "é": slicing also works with byte offsets
//	s[0] = 'H' // compile error: strings are immutable
//
// To count characters (Unicode code points, which Go calls "runes"), use
// utf8.RuneCountInString from the unicode/utf8 package.
//
// To "change" a string, build a new one: concatenate with +, slice it, or
// convert to a []byte, edit that, and convert back. Both []byte(s) and
// string(b) make a copy, so the original string stays untouched.
//
// Passing and slicing strings is cheap: a string is just a
// (pointer, length) pair, and a substring shares the original bytes.
//
// Make the program compile and print the expected output.

package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "héllo, 世界"

	fmt.Println("bytes:", len(s))
	fmt.Println("runes:", utf8.RuneCountInString(s))
	fmt.Printf("first byte: %d (%c)\n", s[0], s[0])
	fmt.Println("world:", s[len(s)-6:]) // each of these characters is 3 bytes

	b := []byte(s)
	b[0] = 'H'
	shout := string(b)
	fmt.Println(shout)
	fmt.Println(s)
}
