// QUIZ TIME! Everything from this chapter in one small package.
//
// A Library keeps track of how many copies of each Book it has. Books are
// map keys, the Library embeds a History, and NewLibrary is its
// constructor. Several things are wrong, and the compiler will only tell
// you about some of them. Read the tests, then hunt.
//
// Things to watch for:
//   - What can be a map key?
//   - What does embedding promote, and what doesn't a named field promote?
//   - What is the zero value of a map, and can you write to it?
//   - Which receivers see the caller's data, and which see a copy? A map
//     inside a copied struct still points at the same map, but other fields
//     do not...

package library

import "errors"

// Book identifies a title by a given author.
type Book struct {
	Title  string
	Author string
}

// History is an append-only log of events.
type History struct {
	events []string
}

// Record appends an event.
func (h *History) Record(event string) {
	h.events = append(h.events, event)
}

// Events returns all recorded events, oldest first.
func (h *History) Events() []string {
	return h.events
}

// Library tracks copies of books and records what happens.
type Library struct {
	History
	copies map[Book]int
}

// NewLibrary returns an empty library, ready to use.
func NewLibrary() *Library {
	return &Library{copies: make(map[Book]int)}
}

// Add adds n copies of b. n must be positive.
func (l *Library) Add(b Book, n int) error {
	if n <= 0 {
		return errors.New("library: must add at least one copy")
	}
	l.copies[b] += n
	l.Record("add " + b.Title)
	return nil
}

// Checkout lends out one copy of b, if one is available.
func (l *Library) Checkout(b Book) bool {
	if l.copies[b] == 0 {
		return false
	}
	l.copies[b]--
	l.Record("checkout " + b.Title)
	return true
}

// Available reports how many copies of b are on the shelf.
func (l *Library) Available(b Book) int {
	return l.copies[b]
}
