package library

import (
	"slices"
	"testing"
)

var (
	gopl = Book{Title: "The Go Programming Language", Author: "Donovan & Kernighan"}
	tour = Book{Title: "A Tour of Go", Author: "The Go Authors"}
)

func TestBookEquality(t *testing.T) {
	again := Book{Title: "A Tour of Go", Author: "The Go Authors"}
	if tour != again {
		t.Errorf("two Books with the same fields should be ==")
	}
}

func TestAddAndCheckout(t *testing.T) {
	l := NewLibrary()
	if err := l.Add(gopl, 2); err != nil {
		t.Fatalf("Add(gopl, 2) = %v, want nil", err)
	}
	if err := l.Add(tour, 0); err == nil {
		t.Errorf("Add(tour, 0) = nil, want an error")
	}
	if got := l.Available(gopl); got != 2 {
		t.Errorf("Available(gopl) = %d, want 2", got)
	}
	for i, want := range []bool{true, true, false} {
		if got := l.Checkout(gopl); got != want {
			t.Errorf("Checkout #%d = %t, want %t", i+1, got, want)
		}
	}
	if got := l.Available(gopl); got != 0 {
		t.Errorf("Available(gopl) after checkouts = %d, want 0", got)
	}
	if l.Checkout(tour) {
		t.Errorf("Checkout(tour) = true, but no copy was ever added")
	}
}

func TestHistory(t *testing.T) {
	l := NewLibrary()
	l.Add(tour, 1)
	l.Checkout(tour)
	want := []string{"add A Tour of Go", "checkout A Tour of Go"}
	if got := l.Events(); !slices.Equal(got, want) {
		t.Errorf("Events() = %q, want %q", got, want)
	}
}
