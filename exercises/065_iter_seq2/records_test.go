package records

import "testing"

func TestLinesAll(t *testing.T) {
	src := NewSource("alpha", "beta", "gamma")
	var got []string
	for n, line := range Lines(src) {
		if n != len(got)+1 {
			t.Errorf("line %q numbered %d, want %d", line, n, len(got)+1)
		}
		got = append(got, line)
	}
	if len(got) != 3 || got[0] != "alpha" || got[2] != "gamma" {
		t.Errorf("Lines yielded %q, want [alpha beta gamma]", got)
	}
	if src.closed != 1 {
		t.Errorf("source closed %d times after a full loop, want 1", src.closed)
	}
}

func TestLinesBreak(t *testing.T) {
	src := NewSource("a", "b", "c", "d", "e")
	for n := range Lines(src) {
		if n == 2 {
			break
		}
	}
	if src.reads != 2 {
		t.Errorf("source read %d lines when the loop broke after 2, want 2", src.reads)
	}
	if src.closed != 1 {
		t.Errorf("source closed %d times after break, want 1", src.closed)
	}
}

func TestFind(t *testing.T) {
	src := NewSource("x", "needle", "y", "z")
	n, ok := Find(Lines(src), "needle")
	if n != 2 || !ok {
		t.Errorf("Find(needle) = %d, %v; want 2, true", n, ok)
	}
	if src.reads != 2 || src.closed != 1 {
		t.Errorf("after Find: %d reads, %d closes; want 2 reads, 1 close", src.reads, src.closed)
	}

	src = NewSource("x", "y")
	n, ok = Find(Lines(src), "needle")
	if n != 0 || ok {
		t.Errorf("Find(missing) = %d, %v; want 0, false", n, ok)
	}
	if src.closed != 1 {
		t.Errorf("source closed %d times after a failed Find, want 1", src.closed)
	}
}
