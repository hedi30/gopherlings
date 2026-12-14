package reverse

import (
	"testing"
	"unicode/utf8"
)

// seeds is the seed corpus: inputs that go test always runs.
var seeds = []string{"hello", "racecar", "", "a"}

func FuzzReverse(f *testing.F) {
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		checkReverse(t, Reverse, s)
	})
}

// checkReverse checks properties that every correct reverse function has.
func checkReverse(t testing.TB, reverse func(string) string, s string) {
	t.Helper()
	if !utf8.ValidString(s) {
		return // only valid UTF-8 text is in scope
	}
	rev := reverse(s)
	if again := reverse(rev); again != s {
		t.Errorf("reverse(reverse(%q)) = %q, want the original back", s, again)
	}
	// TODO: add a property that byte-wise reversal breaks.
}
