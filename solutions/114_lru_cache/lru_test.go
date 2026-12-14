package lru

import (
	"fmt"
	"slices"
	"sync"
	"testing"
)

func TestGetPutBasics(t *testing.T) {
	c := New[string, int](2)
	if v, ok := c.Get("missing"); ok || v != 0 {
		t.Fatalf("Get on empty cache = (%v, %v), want (0, false)", v, ok)
	}
	c.Put("a", 1)
	c.Put("b", 2)
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Errorf(`Get("a") = (%v, %v), want (1, true)`, v, ok)
	}
	if v, ok := c.Get("b"); !ok || v != 2 {
		t.Errorf(`Get("b") = (%v, %v), want (2, true)`, v, ok)
	}
	if got := c.Len(); got != 2 {
		t.Errorf("Len() = %d, want 2", got)
	}
}

func TestEvictsLeastRecentlyUsed(t *testing.T) {
	c := New[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Get("a")    // a is now the most recently used, b the least
	c.Put("c", 3) // must evict b, not a
	if _, ok := c.Get("b"); ok {
		t.Errorf(`"b" should have been evicted: Get("a") made "a" more recent than "b"`)
	}
	if _, ok := c.Get("a"); !ok {
		t.Errorf(`"a" was evicted, but it was used more recently than "b"`)
	}
	if v, ok := c.Get("c"); !ok || v != 3 {
		t.Errorf(`Get("c") = (%v, %v), want (3, true)`, v, ok)
	}
	if got := c.Len(); got != 2 {
		t.Errorf("Len() = %d after eviction, want 2 (capacity)", got)
	}
}

func TestPutExistingKeyUpdatesAndRefreshes(t *testing.T) {
	c := New[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("a", 10) // update: no growth, a becomes most recent
	if got := c.Len(); got != 2 {
		t.Fatalf("Len() = %d after overwriting a key, want 2 (overwrite must not add an entry)", got)
	}
	c.Put("c", 3) // must evict b
	if v, ok := c.Get("a"); !ok || v != 10 {
		t.Errorf(`Get("a") = (%v, %v), want (10, true): Put on an existing key must update it and mark it as recently used`, v, ok)
	}
	if _, ok := c.Get("b"); ok {
		t.Errorf(`"b" should have been evicted`)
	}
}

func TestKeysOrder(t *testing.T) {
	c := New[int, string](3)
	c.Put(1, "one")
	c.Put(2, "two")
	c.Put(3, "three")
	if got, want := c.Keys(), []int{3, 2, 1}; !slices.Equal(got, want) {
		t.Fatalf("Keys() = %v, want %v (most recent first)", got, want)
	}
	c.Get(1)
	if got, want := c.Keys(), []int{1, 3, 2}; !slices.Equal(got, want) {
		t.Fatalf("after Get(1): Keys() = %v, want %v", got, want)
	}
	c.Put(4, "four")
	if got, want := c.Keys(), []int{4, 1, 3}; !slices.Equal(got, want) {
		t.Fatalf("after Put(4): Keys() = %v, want %v", got, want)
	}
	if got := New[int, int](1).Keys(); got == nil || len(got) != 0 {
		t.Errorf("Keys() on an empty cache = %#v, want an empty non-nil slice", got)
	}
}

func TestPeekDoesNotTouch(t *testing.T) {
	c := New[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	if v, ok := c.Peek("a"); !ok || v != 1 {
		t.Fatalf(`Peek("a") = (%v, %v), want (1, true)`, v, ok)
	}
	if _, ok := c.Peek("zzz"); ok {
		t.Fatalf(`Peek("zzz") reported a missing key as present`)
	}
	c.Put("c", 3) // a is still the least recent: Peek must not refresh it
	if _, ok := c.Peek("a"); ok {
		t.Errorf(`"a" should have been evicted: Peek must not change the recency order`)
	}
}

func TestDelete(t *testing.T) {
	c := New[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	if !c.Delete("a") {
		t.Errorf(`Delete("a") = false, want true`)
	}
	if c.Delete("a") {
		t.Errorf(`second Delete("a") = true, want false`)
	}
	if _, ok := c.Get("a"); ok {
		t.Errorf(`Get("a") found a deleted key`)
	}
	if got := c.Len(); got != 1 {
		t.Errorf("Len() = %d after Delete, want 1", got)
	}
	// Deleting must free the slot: no eviction when adding one more.
	c.Put("c", 3)
	if _, ok := c.Get("b"); !ok {
		t.Errorf(`"b" was evicted although the cache had room after Delete (did Delete forget the list?)`)
	}
	if got, want := c.Keys(), []string{"b", "c"}; !slices.Equal(got, want) {
		t.Errorf("Keys() = %v, want %v", got, want)
	}
}

func TestOnEvict(t *testing.T) {
	type pair struct {
		k string
		v int
	}
	var evicted []pair
	c := New[string, int](2).OnEvict(func(k string, v int) {
		evicted = append(evicted, pair{k, v})
	})
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("a", 11) // overwrite: no callback
	c.Delete("b")  // delete: no callback
	c.Put("c", 3)
	c.Put("d", 4) // evicts a
	c.Put("e", 5) // evicts c
	want := []pair{{"a", 11}, {"c", 3}}
	if !slices.Equal(evicted, want) {
		t.Errorf("OnEvict saw %v, want %v (only capacity evictions, with the evicted key and its latest value)", evicted, want)
	}
}

func TestCapacityOne(t *testing.T) {
	c := New[int, int](1)
	for i := range 5 {
		c.Put(i, i*i)
	}
	if got := c.Len(); got != 1 {
		t.Fatalf("Len() = %d, want 1", got)
	}
	if v, ok := c.Get(4); !ok || v != 16 {
		t.Errorf("Get(4) = (%v, %v), want (16, true)", v, ok)
	}
}

func TestNewPanicsOnBadCapacity(t *testing.T) {
	for _, capacity := range []int{0, -1} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("New(%d) did not panic", capacity)
				}
			}()
			New[string, string](capacity)
		}()
	}
}

func TestAll(t *testing.T) {
	c := New[string, int](3)
	c.Put("x", 1)
	c.Put("y", 2)
	c.Put("z", 3)
	var keys []string
	var sum int
	for k, v := range c.All() {
		keys = append(keys, k)
		sum += v
		c.Get("x") // must not deadlock: All iterates over a snapshot
	}
	if want := []string{"z", "y", "x"}; !slices.Equal(keys, want) {
		t.Errorf("All() yielded keys %v, want %v", keys, want)
	}
	if sum != 6 {
		t.Errorf("All() values summed to %d, want 6", sum)
	}

	// Breaking out early must work (yield returns false).
	n := 0
	for range c.All() {
		n++
		break
	}
	if n != 1 {
		t.Errorf("break after first element ran %d iterations", n)
	}
}

func TestConcurrentUse(t *testing.T) {
	c := New[string, int](16)
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 500 {
				k := fmt.Sprint((g*7 + i) % 40)
				c.Put(k, i)
				c.Get(k)
				c.Peek(k)
				if i%10 == 0 {
					c.Delete(k)
					c.Keys()
					c.Len()
				}
			}
		})
	}
	wg.Wait()
	if n := c.Len(); n > 16 {
		t.Errorf("Len() = %d after concurrent use, exceeds capacity 16", n)
	}
	if n, k := c.Len(), len(c.Keys()); n != k {
		t.Errorf("Len() = %d but Keys() has %d entries: map and list are out of sync", n, k)
	}
}
