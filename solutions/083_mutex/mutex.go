// Channels are great for passing data around, but sometimes several
// goroutines just need to share one piece of state. Then you lock it:
//
//	type Cache struct {
//		mu    sync.Mutex        // guards items
//		items map[string]string
//	}
//
//	func (c *Cache) Put(k, v string) {
//		c.mu.Lock()
//		defer c.mu.Unlock()
//		c.items[k] = v
//	}
//
// Unlike Rust's Mutex<T>, Go's mutex does not own the data. Nothing stops
// you from touching items without the lock; the "guards items" comment and
// your discipline are all you have. That is why `go test -race` exists:
// it watches memory accesses at run time and reports a DATA RACE when two
// goroutines touch the same memory without synchronisation.
// (Maps are extra touchy: concurrent writes can crash the whole program.)
//
// Gotchas:
//   - The zero sync.Mutex is unlocked and ready, no constructor needed.
//   - Never copy a mutex after first use. A value receiver copies the whole
//     struct, mutex included, so every call would lock its own private
//     copy. `go vet` (copylocks) catches this. Use pointer receivers.
//   - sync.RWMutex allows many readers OR one writer, when reads dominate.
//
// This exercise runs with -race. Make Tally safe for concurrent use.

package mutex

import "sync"

// Tally counts votes per option. It is safe for concurrent use.
type Tally struct {
	mu    sync.Mutex // guards votes
	votes map[string]int
}

// NewTally returns an empty Tally.
func NewTally() *Tally {
	return &Tally{votes: make(map[string]int)}
}

// Vote records one vote for option.
func (t *Tally) Vote(option string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.votes[option]++
}

// Count returns the number of votes for option.
func (t *Tally) Count(option string) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.votes[option]
}
