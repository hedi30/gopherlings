package wordcount

import (
	"maps"
	"slices"
	"testing"
)

func TestCount(t *testing.T) {
	text := "Go is fun.\nGO, go!\tZig is (also) fun -- isn't it?"
	want := map[string]int{
		"go": 3, "is": 2, "fun": 2, "zig": 1, "also": 1, "isn't": 1, "it": 1, "--": 1,
	}
	got := Count(text)
	if !maps.Equal(got, want) {
		t.Errorf("Count(%q) =\n  %v\nwant\n  %v", text, got, want)
	}
	if got := Count(""); len(got) != 0 {
		t.Errorf("Count(\"\") = %v, want an empty map", got)
	}
	if got := Count("... !!! ?"); len(got) != 0 {
		t.Errorf("Count(%q) = %v, want an empty map (punctuation only)", "... !!! ?", got)
	}
}

func TestTop(t *testing.T) {
	counts := map[string]int{
		"go": 5, "rust": 2, "zig": 2, "c": 2, "odin": 2, "nim": 2, "d": 1, "v": 1,
	}
	want := []string{"go", "c", "nim", "odin", "rust", "zig", "d"}
	// Map order is random, so try many times: a missing tie-breaker can't hide.
	for range 50 {
		if got := Top(counts, 7); !slices.Equal(got, want) {
			t.Fatalf("Top(%v, 7) = %q, want %q", counts, got, want)
		}
	}
	if got := Top(counts, 1); !slices.Equal(got, []string{"go"}) {
		t.Errorf("Top(counts, 1) = %q, want [go]", got)
	}
	if got := Top(map[string]int{"a": 1, "b": 1}, 5); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("Top({a:1 b:1}, 5) = %q, want [a b]", got)
	}
}

func TestReport(t *testing.T) {
	text := "the cat and the hat and the bat"
	want := "the: 3\nand: 2\nbat: 1\n"
	if got := Report(text, 3); got != want {
		t.Errorf("Report(%q, 3) =\n%s\nwant\n%s", text, got, want)
	}
	text = "Gopher gophers GOPHER! gopher? " + "x x x x x x x x x x x x"
	want = "x: 12\ngopher: 3\n"
	if got := Report(text, 2); got != want {
		t.Errorf("Report(%q, 2) =\n%s\nwant\n%s", text, got, want)
	}
}
