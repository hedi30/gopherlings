package waitgroup

import (
	"slices"
	"strings"
	"testing"
)

func TestLengthsSmall(t *testing.T) {
	words := []string{"go", "gopher", "", "héllo"}
	want := []int{2, 6, 0, 5}
	if got := Lengths(words); !slices.Equal(got, want) {
		t.Errorf("Lengths(%q) = %v, want %v", words, got, want)
	}
}

func TestLengthsMany(t *testing.T) {
	var words []string
	var want []int
	for i := range 200 {
		words = append(words, strings.Repeat("x", i))
		want = append(want, i)
	}
	for range 5 {
		if got := Lengths(words); !slices.Equal(got, want) {
			t.Fatalf("Lengths of 200 words returned %v...; some results are missing (did Wait return too early?)", got[:10])
		}
	}
}
