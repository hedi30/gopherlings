package quiz

import (
	"slices"
	"testing"
)

func TestNewSet(t *testing.T) {
	s := NewSet("go", "zig", "go")
	if s.Len() != 2 || !s.Has("go") || !s.Has("zig") || s.Has("rust") {
		t.Errorf("NewSet(go, zig, go): Len=%d Has(go)=%v Has(zig)=%v Has(rust)=%v; want 2 true true false",
			s.Len(), s.Has("go"), s.Has("zig"), s.Has("rust"))
	}
	empty := NewSet[int]()
	empty.Add(1)
	if !empty.Has(1) || empty.Len() != 1 {
		t.Error("NewSet[int]() then Add(1): set does not contain 1")
	}
}

func TestAllBreak(t *testing.T) {
	s := NewSet(1, 2, 3, 4, 5)
	n := 0
	for range s.All() {
		n++
		if n == 2 {
			break
		}
	}
	if n != 2 {
		t.Errorf("loop ran %d times, want 2", n)
	}
}

func TestUnion(t *testing.T) {
	a := NewSet(1, 2, 3)
	b := NewSet(3, 4)
	u := a.Union(b)
	if u == nil {
		t.Fatal("Union returned nil")
	}
	if got := Sorted(u); !slices.Equal(got, []int{1, 2, 3, 4}) {
		t.Errorf("{1 2 3} ∪ {3 4} = %v, want [1 2 3 4]", got)
	}
	if a.Len() != 3 || b.Len() != 2 {
		t.Errorf("Union modified its operands: len(a)=%d len(b)=%d, want 3 and 2", a.Len(), b.Len())
	}
}

func TestSorted(t *testing.T) {
	s := NewSet("pear", "apple", "fig")
	if got := Sorted(s); !slices.Equal(got, []string{"apple", "fig", "pear"}) {
		t.Errorf("Sorted = %q, want [apple fig pear]", got)
	}
}
