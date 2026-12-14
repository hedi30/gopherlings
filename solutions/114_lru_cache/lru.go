// Every busy service caches something, and the classic eviction policy is
// LRU: when the cache is full, throw out the entry that was used least
// recently. The textbook O(1) design combines two structures:
//
//	map[K]*list.Element         find an entry by key in O(1)
//	container/list (doubly linked) keep entries in recency order:
//	                            front = most recently used, back = least
//
// Get and Put move the touched element to the front (list.MoveToFront);
// when Put overflows the capacity, the element at the back is removed from
// both the list and the map.
//
// container/list stores values as `any`, so you will need a type assertion
// when reading an element back: el.Value.(*entry[K, V]). Wrapping all of
// this in a generic Cache[K, V] gives callers a fully typed API.
//
// The cache must also be safe for concurrent use (the tests run with -race).
// Note that even Get mutates the list, so a sync.RWMutex read lock is NOT
// enough there - use a plain sync.Mutex.
//
// Read README.md, then fill in every TODO in lru.go and iter.go.

package lru

import (
	"container/list"
	"sync"
)

// Cache is a fixed-capacity, least-recently-used cache. It is safe for
// concurrent use. The zero value is not usable; create one with New.
type Cache[K comparable, V any] struct {
	mu       sync.Mutex
	capacity int
	ll       *list.List // of *entry[K, V]; front = most recently used
	items    map[K]*list.Element
	onEvict  func(K, V)
}

// entry is what the list elements hold.
type entry[K comparable, V any] struct {
	key   K
	value V
}

// New returns an empty cache that holds at most capacity entries.
// It panics if capacity < 1, because such a cache could never hold anything.
func New[K comparable, V any](capacity int) *Cache[K, V] {
	if capacity < 1 {
		panic("lru: capacity must be at least 1")
	}
	return &Cache[K, V]{
		capacity: capacity,
		ll:       list.New(),
		items:    make(map[K]*list.Element),
	}
}

// OnEvict registers f to be called whenever an entry is evicted because the
// cache was full. It is not called for Delete or for overwriting a key.
// f is called with the cache's lock held, so it must not call back into the
// cache. OnEvict returns c so it can be chained after New.
func (c *Cache[K, V]) OnEvict(f func(key K, value V)) *Cache[K, V] {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onEvict = f
	return c
}

// Get returns the value stored for key and marks it as most recently used.
// The boolean reports whether the key was present.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.items[key]
	if !ok {
		var zero V
		return zero, false
	}
	c.ll.MoveToFront(el)
	return el.Value.(*entry[K, V]).value, true
}

// Peek is like Get but does not change the recency order.
func (c *Cache[K, V]) Peek(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.items[key]
	if !ok {
		var zero V
		return zero, false
	}
	return el.Value.(*entry[K, V]).value, true
}

// Put stores value under key and marks it as most recently used. If the key
// already exists its value is replaced. If adding a new key makes the cache
// exceed its capacity, the least recently used entry is evicted.
func (c *Cache[K, V]) Put(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.items[key]; ok {
		el.Value.(*entry[K, V]).value = value
		c.ll.MoveToFront(el)
		return
	}
	c.items[key] = c.ll.PushFront(&entry[K, V]{key: key, value: value})
	if c.ll.Len() > c.capacity {
		oldest := c.ll.Back()
		e := c.ll.Remove(oldest).(*entry[K, V])
		delete(c.items, e.key)
		if c.onEvict != nil {
			c.onEvict(e.key, e.value)
		}
	}
}

// Delete removes key from the cache and reports whether it was present.
func (c *Cache[K, V]) Delete(key K) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.items[key]
	if !ok {
		return false
	}
	c.ll.Remove(el)
	delete(c.items, key)
	return true
}

// Len returns the number of entries in the cache.
func (c *Cache[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ll.Len()
}
