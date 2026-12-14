// Quiz time! Put chapter 06 together: a generic Set type, an iterator
// method, and the slices/maps helpers.
//
// A set in Go is usually a map whose values carry no information:
//
//	map[T]struct{}       // struct{} takes zero bytes
//
// Set below compiles but has FOUR problems. Hunt them down with the tests:
//   - one way of building a Set panics the moment you add something;
//   - one method doesn't respect what yield tells it;
//   - one function has a constraint that's too weak for what it does;
//   - Union is not written yet.
//
// Remember what you learned: the zero value of a map, `comparable` vs
// cmp.Ordered, stopping when yield returns false, and the slices and maps
// packages (maps.Keys, slices.Sorted, maps.Copy...). Rust has HashSet;
// Go has this - and it's fine.

package quiz

import (
	"cmp"
	"iter"
	"maps"
	"slices"
)

// Set is an unordered collection of distinct values.
type Set[T comparable] struct {
	m map[T]struct{}
}

// NewSet returns a set holding the given items.
func NewSet[T comparable](items ...T) *Set[T] {
	s := &Set[T]{m: make(map[T]struct{}, len(items))}
	for _, it := range items {
		s.Add(it)
	}
	return s
}

// Add puts v in the set. Adding a value twice has no effect.
func (s *Set[T]) Add(v T) { s.m[v] = struct{}{} }

// Has reports whether v is in the set.
func (s *Set[T]) Has(v T) bool {
	_, ok := s.m[v]
	return ok
}

// Len returns the number of values in the set.
func (s *Set[T]) Len() int { return len(s.m) }

// All yields every value in the set, in no particular order.
func (s *Set[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range s.m {
			if !yield(v) {
				return
			}
		}
	}
}

// Union returns a NEW set with every value that is in s or in other.
// Neither s nor other may be modified.
func (s *Set[T]) Union(other *Set[T]) *Set[T] {
	out := &Set[T]{m: maps.Clone(s.m)}
	maps.Copy(out.m, other.m)
	return out
}

// Sorted returns the values of s in ascending order.
func Sorted[T cmp.Ordered](s *Set[T]) []T {
	return slices.Sorted(s.All())
}
