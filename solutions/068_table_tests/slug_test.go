package slug

import "testing"

// slugTests is the table: every case has a name, an input and the output
// Slugify should produce.
var slugTests = []struct {
	name string
	in   string
	want string
}{
	{"single word", "hello", "hello"},
	{"upper case", "Hello World", "hello-world"},
	{"digits", "Go 1.27", "go-1-27"},
	{"punctuation run", "rock & roll!!", "rock-roll"},
	{"leading and trailing", "  -spaced out-  ", "spaced-out"},
	{"only separators", "?!", ""},
	{"empty", "", ""},
}

func TestSlugify(t *testing.T) {
	for _, tc := range slugTests {
		if got := Slugify(tc.in); got != tc.want {
			t.Errorf("Slugify(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
