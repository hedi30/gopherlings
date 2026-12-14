// Once other people import your package, every exported name is a promise
// you have to keep. Go proverbs for designing that surface:
//
//   - Hide your state. Exported fields let callers bypass your invariants
//     (and break your locking). Keep fields unexported and offer methods.
//     A constructor (`func New(...) *T`) sets things up properly - a nil map
//     in a zero-value struct is a panic waiting to happen.
//
//   - "Accept interfaces, return structs." Take the smallest interface you
//     need (io.Reader, not *os.File) so callers can pass a file, a network
//     connection, a strings.Reader in a test... Return the concrete type so
//     callers get all its methods and docs, and can define their own
//     interface if they want one.
//
//   - Interfaces belong to the CONSUMER. Go interfaces are satisfied
//     implicitly (no `impl Trait for T`), so the package that needs an
//     abstraction declares it - not the package that implements it. A
//     "Storer" interface next to its only implementation is a Java habit.
//
// kv_test.go is written by a user of this package. Redesign the API so their
// code compiles and the tests pass.

package kv

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Storer is implemented by Store.
type Storer interface {
	Get(key string) (string, bool)
	Set(key, value string)
	Load(f *os.File) error
	Len() int
}

// Store is an in-memory key/value store.
type Store struct {
	Data map[string]string
}

// New returns an empty store.
func New() Storer {
	return &Store{Data: map[string]string{}}
}

// Get returns the value for key, and whether it was present.
func (s *Store) Get(key string) (string, bool) {
	v, ok := s.Data[key]
	return v, ok
}

// Set stores value under key.
func (s *Store) Set(key, value string) {
	s.Data[key] = value
}

// Len returns the number of keys.
func (s *Store) Len() int {
	return len(s.Data)
}

// Load reads "key=value" lines into the store. Blank lines are skipped.
func (s *Store) Load(f *os.File) error {
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("line %d: missing '=' in %q", n, line)
		}
		s.Set(strings.TrimSpace(k), strings.TrimSpace(v))
	}
	return sc.Err()
}
