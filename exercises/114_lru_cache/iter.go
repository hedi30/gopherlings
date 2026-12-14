package lru

import "iter"

// Keys returns the keys from most to least recently used.
// It does not change the recency order.
func (c *Cache[K, V]) Keys() []K {
	// TODO
	panic("TODO")
}

// All returns an iterator over the entries from most to least recently used,
// for use with range-over-func:
//
//	for k, v := range cache.All() { ... }
//
// It iterates over a snapshot taken when iteration starts, so the loop body
// may safely call other methods of the cache. Iterating does not change the
// recency order.
func (c *Cache[K, V]) All() iter.Seq2[K, V] {
	// TODO: return a func(yield func(K, V) bool). Copy the entries while holding
	// the lock, release it, THEN call yield - and stop as soon as yield returns false.
	panic("TODO")
}
