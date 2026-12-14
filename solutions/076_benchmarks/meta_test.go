package join

// This file checks your benchmark and JoinBuilder. Don't edit it.

import (
	"flag"
	"testing"
)

func TestBenchJoinUsesLoop(t *testing.T) {
	// Run a fixed 50 iterations instead of the default one second.
	if err := flag.Set("test.benchtime", "50x"); err != nil {
		t.Fatal(err)
	}
	starts, calls := 0, 0
	inputs := map[*string]bool{}
	r := testing.Benchmark(func(b *testing.B) {
		starts++
		benchJoin(b, func(words []string, sep string) string {
			calls++
			if len(words) > 0 {
				inputs[&words[0]] = true
			}
			return JoinPlus(words, sep)
		})
	})
	switch {
	case calls == 0 || r.N == 0:
		t.Fatal("benchJoin never calls join")
	case starts != 1:
		t.Errorf("the benchmark function ran %d times; with b.Loop it runs once", starts)
	case calls != r.N:
		t.Errorf("join was called %d times in %d iterations; call it exactly once per iteration", calls, r.N)
	case len(inputs) != 1:
		t.Errorf("join got %d different input slices; build the words once, before the loop", len(inputs))
	}
}

func TestJoinBuilderAllocs(t *testing.T) {
	words := makeWords(1000)
	allocs := testing.AllocsPerRun(20, func() { JoinBuilder(words, " ") })
	if allocs > 1 {
		t.Errorf("JoinBuilder(1000 words) makes %.0f allocations, want 1 (reserve the space first)", allocs)
	}
}
