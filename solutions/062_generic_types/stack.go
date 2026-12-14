// Types can have type parameters too:
//
//	type Box[T any] struct{ value T }
//	type Pair[K comparable, V any] struct { Key K; Value V }
//
//	b := Box[int]{value: 3}   // a type must be instantiated to be used
//
// Methods are declared on the generic type, and the receiver must repeat
// the type parameters (by position - you may rename them, or use _):
//
//	func (b *Box[T]) Get() T { return b.value }
//
// Here's the big surprise for Rust folks: a METHOD CANNOT HAVE ITS OWN
// type parameters. No `fn map<U>(&self, ...)`. Methods only get the
// parameters of their receiver type. When you need a new one, write a
// plain top-level function instead. (You'll do the same for iterator
// Map and Filter in a few exercises.)
//
// Fix the Stack below: one method has a receiver that forgets its type
// parameter, and Map has to become a function, MapStack, with the
// signature the tests expect: MapStack(s, f) returns a new *Stack[U].
// Look at how Pop handles the zero value and clears the old slot - after
// popping, the slice shouldn't keep the item alive for the GC.

package stack

import (
	"cmp"
	"fmt"
	"slices"
)

// Stack is a last-in, first-out stack. Its zero value is an empty stack.
type Stack[T any] struct {
	items []T
}

// Push puts v on top of the stack.
func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

// Pop removes and returns the top element, or the zero value and false.
func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	top := s.items[len(s.items)-1]
	s.items[len(s.items)-1] = zero // don't keep a reference around
	s.items = s.items[:len(s.items)-1]
	return top, true
}

// Len returns the number of elements on the stack.
func (s *Stack[T]) Len() int { return len(s.items) }

// MapStack returns a new stack with f applied to every element, bottom to top.
func MapStack[T, U any](s *Stack[T], f func(T) U) *Stack[U] {
	out := &Stack[U]{}
	for _, v := range s.items {
		out.Push(f(v))
	}
	return out
}

// Pair is a key with a value.
type Pair[K comparable, V any] struct {
	Key   K
	Value V
}

func (p Pair[K, V]) String() string { return fmt.Sprintf("%v=%v", p.Key, p.Value) }

// SortedPairs returns the entries of m as pairs, sorted by key.
func SortedPairs[K cmp.Ordered, V any](m map[K]V) []Pair[K, V] {
	pairs := make([]Pair[K, V], 0, len(m))
	for k, v := range m {
		pairs = append(pairs, Pair[K, V]{k, v})
	}
	slices.SortFunc(pairs, func(a, b Pair[K, V]) int { return cmp.Compare(a.Key, b.Key) })
	return pairs
}
