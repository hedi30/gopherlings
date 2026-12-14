package atomics

import (
	"sync"
	"testing"
)

func TestZeroValue(t *testing.T) {
	var s Stats
	if s.Requests() != 0 || s.Peak() != 0 {
		t.Errorf("zero Stats: Requests()=%d Peak()=%d, want 0 and 0", s.Requests(), s.Peak())
	}
	s.Inc()
	s.Observe(3)
	s.Observe(1)
	if s.Requests() != 1 || s.Peak() != 3 {
		t.Errorf("after Inc, Observe(3), Observe(1): Requests()=%d Peak()=%d, want 1 and 3", s.Requests(), s.Peak())
	}
}

func TestConcurrent(t *testing.T) {
	const workers, each = 16, 1000
	var s Stats
	start := make(chan struct{})
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			<-start
			for i := range each {
				s.Inc()
				s.Observe(int64(i*workers + w)) // every worker sees a different set of values
				_ = s.Peak()
			}
		})
	}
	close(start)
	wg.Wait()

	if got := s.Requests(); got != workers*each {
		t.Errorf("Requests() = %d, want %d (increments were lost)", got, workers*each)
	}
	if got, want := s.Peak(), int64(workers*each-1); got != want {
		t.Errorf("Peak() = %d, want %d", got, want)
	}
}
