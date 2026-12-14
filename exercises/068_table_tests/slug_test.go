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
	// TODO: add cases. Think about upper case, digits, punctuation and runs
	// of spaces, and separators at the start or end.
}

func TestSlugify(t *testing.T) {
	for _, tc := range slugTests {
		// TODO: call Slugify(tc.in) and, if the result isn't tc.want, report
		// it with t.Errorf in the "Slugify(%q) = %q, want %q" style.
		_ = tc
		t.Fatal("TODO: write the loop body")
	}
}
