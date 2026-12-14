package lru

import "iter"

// Keys returns the keys from most to least recently used.
// It does not change the recency order.
func (c *Cache[K, V]) Keys() []K {
	c.mu.Lock()
	defer c.mu.Unlock()
	keys := make([]K, 0, c.ll.Len())
	for el := c.ll.Front(); el != nil; el = el.Next() {
		keys = append(keys, el.Value.(*entry[K, V]).key)
	}
	return keys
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
	return func(yield func(K, V) bool) {
		c.mu.Lock()
		snapshot := make([]entry[K, V], 0, c.ll.Len())
		for el := c.ll.Front(); el != nil; el = el.Next() {
			snapshot = append(snapshot, *el.Value.(*entry[K, V]))
		}
		c.mu.Unlock()
		for _, e := range snapshot {
			if !yield(e.key, e.value) {
				return
			}
		}
	}
}
