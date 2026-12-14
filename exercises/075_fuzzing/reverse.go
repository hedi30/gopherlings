// FUZZING: instead of you picking inputs, Go generates them, guided by
// coverage, and checks PROPERTIES that must hold for every input:
//
//	func FuzzReverse(f *testing.F) {
//		f.Add("hello")                            // seed corpus
//		f.Fuzz(func(t *testing.T, s string) {     // the fuzz target
//			if Reverse(Reverse(s)) != s { t.Errorf(...) }
//		})
//	}
//
// A plain `go test` doesn't fuzz. It runs the fuzz target once per seed
// (and once per file in testdata/fuzz/FuzzReverse/), like a table test.
// To really fuzz:
//
//	go test -run '^$' -fuzz FuzzReverse -fuzztime 10s ./exercises/075_fuzzing
//
// When the fuzzer finds a failing input it saves it in testdata/fuzz/...,
// and from then on every plain `go test` replays it as a regression test.
// Commit those files! (It's the same idea as cargo-fuzz or Zig's
// std.testing.fuzz, built into the go tool.)
//
// Good properties don't restate the implementation. They check
// round-trips, invariants ("the output is valid UTF-8"), or agreement with
// a slow but obviously correct version.
//
// Reverse below reverses BYTES. It works for "hello". But "héllo"?
// In reverse_test.go:
//  1. Add a seed that exposes the bug (non-ASCII text).
//  2. checkReverse only tests the round-trip, which byte-reversing passes!
//     Add a property that catches it.
//  3. Now FuzzReverse fails, so fix Reverse.
//
// meta_test.go checks steps 1 and 2 by running checkReverse on your seeds
// with the byte-reversing version.

package reverse

// Reverse returns s with its characters in reverse order.
func Reverse(s string) string {
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}
