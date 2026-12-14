// A rune is Go's name for a Unicode code point. It is an alias for int32,
// and rune literals use single quotes: 'a', 'é', '世'.
//
// range over a string decodes UTF-8 for you. Each step yields the BYTE
// offset where a rune starts, and the rune itself:
//
//	for i, r := range "hé世!" {
//		fmt.Println(i, string(r)) // 0 h, 1 é, 3 世, 6 !
//	}
//
// Note how the offsets jump: 0, 1, 3, 6. A plain byte loop
// (for i := 0; i < len(s); i++) walks over bytes instead, and chops
// multi-byte characters in half.
//
// []rune(s) converts a string into a slice with one rune per character,
// and string(runes) converts back. Handy when you need to index or reverse
// by character - at the cost of a copy and 4 bytes per rune.
//
// The unicode package classifies runes (unicode.IsLetter, IsUpper, ToLower...)
// and unicode/utf8 has the low-level helpers (RuneLen, DecodeRuneInString...).
//
// Both functions below work for ASCII but break on "héllo, 世界". Fix them.

package runes

// Reverse returns s with its characters (runes) in reverse order.
func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// Truncate returns the first n characters (runes) of s, or all of s if it
// has n characters or fewer. It must never cut a character in half.
func Truncate(s string, n int) string {
	count := 0
	for i := range s {
		if count == n {
			return s[:i]
		}
		count++
	}
	return s
}
