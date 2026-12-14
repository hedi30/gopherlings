# 114 lru_cache

A generic, concurrency-safe, fixed-size **least-recently-used cache** - the kind
you find in front of databases, DNS resolvers and template renderers.

```go
c := lru.New[string, *User](1000).OnEvict(func(id string, u *User) {
	log.Printf("evicted %s", id)
})
c.Put("42", u)
if u, ok := c.Get("42"); ok { ... }
for id, u := range c.All() { ... } // most recent first
```

## Design

```
items map[K]*list.Element ───┐
                             ▼
ll:  front [ e3 ] <-> [ e1 ] <-> [ e2 ] back
     most recently used          least recently used (evicted next)
```

Every operation is O(1) except `Keys` and `All`, which are O(n).

## API (all methods are safe for concurrent use)

| method       | behaviour                                                                |
|--------------|--------------------------------------------------------------------------|
| `New(cap)`   | empty cache; panics if `cap < 1` (given)                                 |
| `OnEvict(f)` | callback for **capacity** evictions only, not Delete/overwrite (given)   |
| `Get(k)`     | value + found; marks k most recently used                                |
| `Peek(k)`    | like Get, but does **not** change the order                              |
| `Put(k, v)`  | insert or overwrite; marks k most recent; evicts the back if over capacity |
| `Delete(k)`  | removes k, reports whether it was there                                  |
| `Len()`      | number of entries                                                        |
| `Keys()`     | keys, most recent first; empty **non-nil** slice when empty              |
| `All()`      | `iter.Seq2[K, V]`, most recent first, over a snapshot                    |

## Things that bite

- `el.Value` is `any`: you need `el.Value.(*entry[K, V])`.
- Remove evicted entries from **both** the list and the map, or they drift apart.
- `Get` reorders the list, so it is a write: a read lock is not enough.
- If `All` held the lock while calling `yield`, a loop body that touches the
  cache would deadlock. Copy first, unlock, then yield. Stop when `yield` returns false.
- The zero value of a type parameter: `var zero V`.
