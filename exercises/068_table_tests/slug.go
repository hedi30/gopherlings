// Welcome to chapter 07! Every pull request to a real Go project comes
// with tests, so from now on YOU write them. In this chapter the code
// under test is (mostly) fine. The _test.go files are what you edit.
//
// Go's testing story in one paragraph: tests live in files ending in
// _test.go, in functions named TestXxx(t *testing.T). `go test` builds and
// runs them. There are no assert macros. You compare, then call t.Errorf
// (record a failure, keep going) or t.Fatalf (record a failure, stop this
// test now). The message style is "got X, want Y":
//
//	t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
//
// The most common shape is the TABLE-DRIVEN test: a slice of anonymous
// structs, one per case, and a single loop that checks them all. Adding a
// case is then one line, and the cases read like a spec.
//
// Your task, in slug_test.go:
//   1. Write the loop body in TestSlugify.
//   2. Add cases to slugTests until your table catches every bug in the
//      broken Slugify versions in meta_test.go. That file is a test of your
//      tests (a tiny "mutation test"). Don't edit it.

package slug

import "strings"

// Slugify turns a title into a URL slug: lower-case ASCII letters and
// digits, with each run of any other characters replaced by a single '-',
// and no '-' at the start or end.
//
//	Slugify("Hello, World!") == "hello-world"
func Slugify(s string) string {
	var b strings.Builder
	pendingDash := false
	for _, r := range strings.ToLower(s) {
		if ('a' <= r && r <= 'z') || ('0' <= r && r <= '9') {
			if pendingDash && b.Len() > 0 {
				b.WriteByte('-')
			}
			pendingDash = false
			b.WriteRune(r)
		} else {
			pendingDash = true
		}
	}
	return b.String()
}
