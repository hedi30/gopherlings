// A key-value store with expiring keys, served over a JSON HTTP API - a tiny
// Redis/memcached. This combines several things you have learned:
//
//   - a map guarded by a sync.RWMutex (many readers OR one writer)
//   - an injected clock (`now func() time.Time`) so tests can travel in time
//   - net/http's ServeMux with method and wildcard patterns (Go 1.22+):
//
//     mux.HandleFunc("GET /kv/{key}", h.get)
//     key := r.PathValue("key")
//
//     A pattern with a method only matches that method. When the path
//     matches but the method doesn't, the mux answers 405 Method Not Allowed
//     for you, with an Allow header. (GET patterns also match HEAD.)
//
//   - encoding/json in both directions, tested with net/http/httptest.
//
// Expiry is lazy: an expired entry stays in the map until Sweep removes it,
// but every method must already treat it as gone.
//
// Read README.md, then implement the TODOs in store.go and api.go.

package kv

import (
	"slices"
	"sync"
	"time"
)

// Store is an in-memory key-value store with optional per-key expiry.
// It is safe for concurrent use.
type Store struct {
	mu    sync.RWMutex
	now   func() time.Time
	items map[string]item
}

type item struct {
	value   string
	expires time.Time // zero means "never"
}

// expired reports whether it has expired at time now. An entry expires AT its
// expiry time: with a TTL of 1s set at t, it is gone at t+1s.
func (it item) expired(now time.Time) bool {
	return !it.expires.IsZero() && !now.Before(it.expires)
}

// NewStore returns an empty store that reads the time from now.
// A nil now means time.Now.
func NewStore(now func() time.Time) *Store {
	if now == nil {
		now = time.Now
	}
	return &Store{now: now, items: make(map[string]item)}
}

// Set stores value under key, replacing any previous value and expiry.
// If ttl > 0 the key expires ttl from now; otherwise it never expires.
func (s *Store) Set(key, value string, ttl time.Duration) {
	it := item{value: value}
	if ttl > 0 {
		it.expires = s.now().Add(ttl)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[key] = it
}

// Get returns the value for key. Expired keys are reported as missing.
func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	it, ok := s.items[key]
	if !ok || it.expired(s.now()) {
		return "", false
	}
	return it.value, true
}

// TTL returns the time left before key expires, or 0 if it never expires.
// The boolean is false if the key is missing or expired.
func (s *Store) TTL(key string) (time.Duration, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	it, ok := s.items[key]
	now := s.now()
	if !ok || it.expired(now) {
		return 0, false
	}
	if it.expires.IsZero() {
		return 0, true
	}
	return it.expires.Sub(now), true
}

// Delete removes key and reports whether it was present (and not expired).
func (s *Store) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.items[key]
	if !ok {
		return false
	}
	delete(s.items, key)
	return !it.expired(s.now())
}

// Keys returns the live (unexpired) keys in sorted order. It never returns
// nil: an empty store gives an empty slice.
func (s *Store) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	now := s.now()
	keys := make([]string, 0, len(s.items))
	for k, it := range s.items {
		if !it.expired(now) {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	return keys
}

// Sweep deletes all expired entries from memory and returns how many it
// removed. A real server would call it periodically from a goroutine.
func (s *Store) Sweep() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	n := 0
	for k, it := range s.items {
		if it.expired(now) {
			delete(s.items, k) // deleting during range is allowed in Go
			n++
		}
	}
	return n
}
