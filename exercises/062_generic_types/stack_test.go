package stack

import (
	"fmt"
	"strconv"
	"testing"
)

func TestStack(t *testing.T) {
	var s Stack[string] // the zero value is ready to use
	if _, ok := s.Pop(); ok {
		t.Fatal("Pop on an empty stack returned ok=true")
	}
	s.Push("a")
	s.Push("b")
	s.Push("c")
	if s.Len() != 3 {
		t.Fatalf("Len() = %d after 3 pushes, want 3", s.Len())
	}
	for _, want := range []string{"c", "b", "a"} {
		if got, ok := s.Pop(); got != want || !ok {
			t.Fatalf("Pop() = %q, %v; want %q, true", got, ok, want)
		}
	}
	if got, ok := s.Pop(); got != "" || ok {
		t.Errorf("Pop() on emptied stack = %q, %v; want \"\", false", got, ok)
	}
}

func TestMapStack(t *testing.T) {
	ints := &Stack[int]{}
	for i := 1; i <= 3; i++ {
		ints.Push(i * 10)
	}
	strs := MapStack(ints, strconv.Itoa) // *Stack[string]
	if strs.Len() != 3 || ints.Len() != 3 {
		t.Fatalf("after MapStack: len(new) = %d, len(old) = %d; want 3, 3", strs.Len(), ints.Len())
	}
	for _, want := range []string{"30", "20", "10"} {
		if got, _ := strs.Pop(); got != want {
			t.Errorf("Pop() on mapped stack = %q, want %q", got, want)
		}
	}
}

func TestPairs(t *testing.T) {
	got := fmt.Sprint(SortedPairs(map[string]int{"b": 2, "a": 1, "c": 3}))
	if want := "[a=1 b=2 c=3]"; got != want {
		t.Errorf("SortedPairs = %s, want %s", got, want)
	}
}
