// For a single number, a mutex is overkill. sync/atomic gives you types
// whose every operation is one indivisible step:
//
//	var hits atomic.Int64 // zero value is 0 and ready to use
//	hits.Add(1)
//	n := hits.Load()
//	hits.Store(0)
//
// (Rust folks: think AtomicI64, but every operation is SeqCst; there are
// no orderings to choose from.) There are also atomic.Int32, Uint64, Bool,
// and atomic.Pointer[T].
//
// `x++` on a plain int is read, add, write: three steps, so two goroutines
// can both read 5 and both write 6. Lost update, and a data race.
//
// Some updates are not a simple Add, like "keep the biggest value seen".
// Load-compare-Store has the same lost-update problem. The classic fix is
// a compare-and-swap (CAS) loop:
//
//	for {
//		old := x.Load()
//		if !shouldReplace(old) {
//			return
//		}
//		if x.CompareAndSwap(old, newValue) {
//			return // nobody changed x between our Load and our swap
//		}
//		// someone else changed it first: loop and look again
//	}
//
// This exercise runs with -race. Make Stats safe for concurrent use
// without a mutex.

package atomics

// Stats collects request statistics. The zero value is ready to use, and
// all methods are safe for concurrent use.
type Stats struct {
	requests int64 // number of calls to Inc
	peak     int64 // highest value ever passed to Observe
}

// Inc counts one request.
func (s *Stats) Inc() {
	s.requests++
}

// Requests returns how many times Inc was called.
func (s *Stats) Requests() int64 {
	return s.requests
}

// Observe records a measurement (for example, a queue length).
// Measurements are never negative.
func (s *Stats) Observe(v int64) {
	if v > s.peak {
		s.peak = v
	}
}

// Peak returns the largest measurement seen so far, or 0 if none.
func (s *Stats) Peak() int64 {
	return s.peak
}
