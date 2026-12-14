// The strings package is your Swiss army knife. A few you'll use daily:
//
//	strings.Fields(" a  b\tc ")        // [a b c]  splits on ANY run of whitespace
//	strings.Split("a,b,,c", ",")       // [a b  c] splits on every sep, keeps empties
//	strings.Join([]string{"a", "b"}, "-") // "a-b"
//	strings.TrimSpace("  hi\n")        // "hi"
//	strings.Trim("--hi--", "-")        // "hi"  (cut a set of chars at both ends)
//	strings.ToUpper("go") / ToLower    // "GO"
//	strings.Contains(s, "x"), HasPrefix, HasSuffix, Index
//	strings.Replace(s, old, new, n)    // replace the first n (n < 0: all)
//	strings.ReplaceAll(s, old, new)    // replace every occurrence
//	strings.Repeat("ab", 3)            // "ababab"
//	strings.Cut("k=v", "=")            // "k", "v", true
//	strings.EqualFold("Go", "GO")      // true: case-insensitive compare
//
// All of them return NEW strings; strings are immutable, remember.
// The bytes package has the same functions for []byte.
//
// Each function below uses the wrong tool, or is missing a step. Fix them
// so the tests pass. `go doc strings.Fields` (or pkg.go.dev/strings) shows
// the docs for any function.

package text

import (
	"strings"
	"unicode"
)

// Slug turns a title into a URL slug: the words (separated by any amount
// of whitespace) in lower case, joined with "-".
// "  Learning   Go\tFAST " becomes "learning-go-fast".
func Slug(title string) string {
	return strings.ToLower(strings.Join(strings.Fields(title), "-"))
}

// ParseTags splits a comma-separated list of tags, trims the spaces
// around each tag, lower-cases it, and drops empty tags.
// " Go, rust ,ZIG,, " becomes [go rust zig].
func ParseTags(s string) []string {
	var tags []string
	for _, t := range strings.Split(s, ",") {
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "" {
			continue
		}
		tags = append(tags, t)
	}
	return tags
}

// IsShouting reports whether s contains at least one letter and none of
// its letters are lower case. "HEY!" is shouting, "Hey!" and "123" are not.
func IsShouting(s string) bool {
	return strings.ContainsFunc(s, unicode.IsLetter) && s == strings.ToUpper(s)
}

// Censor replaces every occurrence of word in s with as many '*' as word
// has bytes. Censor("darn it, darn", "darn") is "**** it, ****".
func Censor(s, word string) string {
	return strings.ReplaceAll(s, word, strings.Repeat("*", len(word)))
}
