// BENCHMARKS live next to tests, in functions named BenchmarkXxx:
//
//	func BenchmarkJoin(b *testing.B) {
//		words := makeWords(1000)       // setup: not timed
//		for b.Loop() {                 // Go 1.24+: the timed part
//			Join(words, " ")
//		}
//	}
//
//	go test -run '^$' -bench . -benchmem ./exercises/076_benchmarks
//
// b.Loop() runs the body as many times as needed for a stable
// measurement. Everything before the loop runs once and is not timed, and
// the compiler can't optimise the loop body away. You'll still see the
// older style everywhere:
//
//	for i := 0; i < b.N; i++ { ... }
//
// That one calls the WHOLE benchmark function several times with growing
// b.N, so any setup inside it is repeated (and usually timed). Prefer
// b.Loop in new code. -benchmem (or b.ReportAllocs()) adds allocs/op,
// often the number that matters most. Compare runs with benchstat
// (golang.org/x/perf) rather than by eye.
//
// The runner only runs `go test`, which compiles benchmarks but doesn't
// run them. So meta_test.go runs yours with testing.Benchmark and checks
// that it uses b.Loop with the setup outside, and testing.AllocsPerRun
// checks JoinBuilder. To do:
//  1. In join_test.go, rewrite benchJoin with b.Loop, setup outside.
//  2. Write JoinBuilder with a strings.Builder that allocates only once.
//     (Builder has a method to reserve capacity up front...)
//
// Run the benchmarks yourself before and after: the difference is dramatic.

package join

import "strings"

// JoinPlus joins words with sep using +=. Each += copies the whole string
// so far, so this is quadratic.
func JoinPlus(words []string, sep string) string {
	out := ""
	for i, w := range words {
		if i > 0 {
			out += sep
		}
		out += w
	}
	return out
}

// JoinBuilder returns the same result as JoinPlus, using a strings.Builder
// and a single allocation.
func JoinBuilder(words []string, sep string) string {
	if len(words) == 0 {
		return ""
	}
	n := len(sep) * (len(words) - 1)
	for _, w := range words {
		n += len(w)
	}
	var b strings.Builder
	b.Grow(n)
	for i, w := range words {
		if i > 0 {
			b.WriteString(sep)
		}
		b.WriteString(w)
	}
	return b.String()
}
