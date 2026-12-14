package join

import (
	"strconv"
	"testing"
)

func makeWords(n int) []string {
	words := make([]string, n)
	for i := range words {
		words[i] = "word" + strconv.Itoa(i)
	}
	return words
}

func TestJoinersAgree(t *testing.T) {
	for _, n := range []int{0, 1, 2, 10} {
		words := makeWords(n)
		if got, want := JoinBuilder(words, ", "), JoinPlus(words, ", "); got != want {
			t.Errorf("JoinBuilder(%d words) = %q, want %q", n, got, want)
		}
	}
}

// benchJoin benchmarks join on 1000 words.
// TODO: use b.Loop, and build the input once, outside the timed loop.
func benchJoin(b *testing.B, join func([]string, string) string) {
	for i := 0; i < b.N; i++ {
		words := makeWords(1000)
		join(words, " ")
	}
}

func BenchmarkJoinPlus(b *testing.B)    { benchJoin(b, JoinPlus) }
func BenchmarkJoinBuilder(b *testing.B) { benchJoin(b, JoinBuilder) }
