// iter.Seq2[K, V] yields PAIRS, and you range over it with two variables:
//
//	for i, v := range slices.All(s) { ... }   // index, value
//	for k, v := range maps.All(m)   { ... }   // key, value
//	for i := range slices.All(s)    { ... }   // only the first of the pair!
//
// Iterators really shine when the values come from somewhere expensive -
// a file, a database cursor, a network stream - because the caller pulls
// only what it needs. But that makes CLEANUP the iterator's job. The
// caller may break out after the first row, and then:
//
//   - yield returns false: stop reading, don't call yield again;
//   - whatever you opened must still be closed.
//
// The idiom: `defer src.Close()` at the top of the iterator function, so
// it runs however the iteration ends (finishing, break, return, or even a
// panic in the loop body).
//
//	return func(yield func(int, Row) bool) {
//		defer cursor.Close()
//		for cursor.Next() {
//			if !yield(n, cursor.Row()) {
//				return // deferred Close still runs
//			}
//		}
//	}
//
// Fix Lines so it stops early and always closes its source exactly once,
// and fix Find, which ranges over the pairs wrongly.

package records

import "iter"

// Source is a pretend file handle: it hands out lines one at a time and
// counts how often it has been read from and closed.
type Source struct {
	lines  []string
	reads  int
	closed int
}

// NewSource returns a Source that will produce the given lines.
func NewSource(lines ...string) *Source { return &Source{lines: lines} }

// Next returns the next line, or "", false when there are no more.
func (s *Source) Next() (string, bool) {
	if s.reads >= len(s.lines) {
		return "", false
	}
	line := s.lines[s.reads]
	s.reads++
	return line, true
}

// Close releases the source.
func (s *Source) Close() { s.closed++ }

// Lines yields (line number, line) for every line of src, numbering from 1.
// It must close src exactly once, even if the caller stops early, and it
// must not read more lines than the caller asked for.
func Lines(src *Source) iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		defer src.Close()
		n := 0
		for {
			line, ok := src.Next()
			if !ok {
				break
			}
			n++
			if !yield(n, line) {
				return
			}
		}
	}
}

// Find returns the number of the first line equal to want, and true.
// It returns 0, false if no line matches.
func Find(seq iter.Seq2[int, string], want string) (int, bool) {
	for n, line := range seq {
		if line == want {
			return n, true
		}
	}
	return 0, false
}
