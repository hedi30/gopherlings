// Code that calls time.Now() directly is hard to test. To check that a
// session expires after 30 minutes, you'd have to... wait 30 minutes? The
// same goes for code that talks straight to a database, the network, or
// rand.
//
// The Go answer is a small INTERFACE at the seam, which the real code
// satisfies with the real thing and tests satisfy with a FAKE:
//
//	type Clock interface{ Now() time.Time }
//
//	type systemClock struct{}
//	func (systemClock) Now() time.Time { return time.Now() }
//
// Go proverb: "the bigger the interface, the weaker the abstraction". One
// method is perfect. Interfaces are satisfied implicitly (no `impl Clock
// for ...` like in Rust), so the test can declare its own fake type, and
// the production package never needs to know it exists. A handy
// compile-time check that a type implements an interface:
//
//	var _ Clock = (*fakeClock)(nil)
//
// Two steps:
//  1. Here: add the Clock interface and a NewStoreWithClock(ttl, clock)
//     constructor, make Store ask its clock for the time, and keep
//     NewStore working with the real clock.
//  2. In session_test.go: give fakeClock its Now and Advance methods.

package session

import "time"

// Store remembers session tokens, which expire ttl after creation.
type Store struct {
	ttl      time.Duration
	sessions map[string]time.Time // token -> creation time
}

// NewStore returns a Store using the system clock.
func NewStore(ttl time.Duration) *Store {
	return &Store{ttl: ttl, sessions: make(map[string]time.Time)}
}

// Create starts a session for token.
func (s *Store) Create(token string) {
	s.sessions[token] = time.Now()
}

// Valid reports whether token has a session younger than the TTL.
func (s *Store) Valid(token string) bool {
	created, ok := s.sessions[token]
	return ok && time.Since(created) < s.ttl
}
