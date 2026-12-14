// EXAMPLE functions are documentation and tests at the same time:
//
//	func ExampleList() {
//		fmt.Println(plural.List([]string{"a", "b"}))
//		// Output: a and b
//	}
//
// `go test` runs every example that ends in an `// Output:` comment and
// compares what it printed with the comment (whitespace at the ends of
// lines is trimmed). If there is NO output comment, the example is only
// compiled, never run. pkg.go.dev shows examples next to the function they're
// named after, so they're the first code your users copy.
//
// Naming: Example (whole package), ExampleList (func List),
// ExampleWallet_Deposit (method), ExampleList_oxford (a second example for
// List: suffixes start with a lower-case letter). go vet complains if the
// name refers to something that doesn't exist. Use `// Unordered output:`
// when the line order isn't deterministic (e.g. printing a map).
//
// Examples usually live in package plural_test, a separate "external" test
// package that can only use the exported API, exactly like a real user.
//
// In example_test.go: ExamplePlural claims something that isn't true, so
// fix its Output. Then write ExampleList, showing one, two and three or more
// words (at least three lines of output). meta_test.go checks that both
// examples exist and have output.

package plural

import (
	"strconv"
	"strings"
)

// Plural returns "<n> <word>", with word in the plural unless n is 1.
// Words ending in s, x, z, ch or sh get "es"; all others get "s".
func Plural(n int, word string) string {
	if n != 1 {
		switch {
		case strings.HasSuffix(word, "s"), strings.HasSuffix(word, "x"),
			strings.HasSuffix(word, "z"), strings.HasSuffix(word, "ch"),
			strings.HasSuffix(word, "sh"):
			word += "es"
		default:
			word += "s"
		}
	}
	return strconv.Itoa(n) + " " + word
}

// List joins words the English way: "a", "a and b", "a, b and c".
// An empty list gives "".
func List(words []string) string {
	switch len(words) {
	case 0:
		return ""
	case 1:
		return words[0]
	}
	return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}
