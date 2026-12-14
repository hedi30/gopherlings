// "The bigger the interface, the weaker the abstraction." - Rob Pike
//
// Go interfaces tend to be TINY, often a single method: io.Reader,
// io.Writer, fmt.Stringer, error. Bigger ones are built by EMBEDDING
// small ones:
//
//	type ReadWriter interface {
//		Reader
//		Writer
//	}
//
// That is exactly how io.ReadWriter is defined. (Like Rust supertraits:
// `trait ReadWrite: Read + Write {}`.)
//
// The matching habit for functions: ACCEPT THE SMALLEST INTERFACE YOU
// NEED. A function that only reads should take a Getter, not a
// GetSetter. Then more types can be passed in, including read-only ones
// and simple test fakes.
//
// Two jobs:
//   - GetSetter is empty. Make it the combination of Getter and Setter.
//   - CopyKey asks for more than it needs. The tests pass a read-only
//     source, so loosen its parameter types.

package kv

// Getter looks up values.
type Getter interface {
	Get(key string) (string, bool)
}

// Setter stores values.
type Setter interface {
	Set(key, value string)
}

// GetSetter can do both.
type GetSetter interface {
	Getter
	Setter
}

// MemStore is an in-memory GetSetter. Its zero value is NOT usable. Use NewMemStore.
type MemStore struct {
	m map[string]string
}

// NewMemStore returns an empty store.
func NewMemStore() *MemStore { return &MemStore{m: map[string]string{}} }

func (s *MemStore) Get(key string) (string, bool) { v, ok := s.m[key]; return v, ok }
func (s *MemStore) Set(key, value string)         { s.m[key] = value }

// CopyKey copies key from src to dst. It reports whether src had the key.
func CopyKey(dst Setter, src Getter, key string) bool {
	v, ok := src.Get(key)
	if ok {
		dst.Set(key, v)
	}
	return ok
}

// Swap exchanges the values of keys a and b. Both keys must exist,
// otherwise Swap does nothing and returns false.
func Swap(gs GetSetter, a, b string) bool {
	va, okA := gs.Get(a)
	vb, okB := gs.Get(b)
	if !okA || !okB {
		return false
	}
	gs.Set(a, vb)
	gs.Set(b, va)
	return true
}
