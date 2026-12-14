package kv

import (
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"
)

// testClock is a manually advanced clock for the tests.
type testClock struct {
	mu sync.Mutex
	t  time.Time
}

func newTestClock() *testClock {
	return &testClock{t: time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)}
}

func (c *testClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *testClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func TestSetGet(t *testing.T) {
	s := NewStore(newTestClock().Now)
	if _, ok := s.Get("a"); ok {
		t.Fatal(`Get("a") on an empty store reported found`)
	}
	s.Set("a", "1", 0)
	s.Set("b", "", 0) // empty values are fine
	if v, ok := s.Get("a"); !ok || v != "1" {
		t.Errorf(`Get("a") = (%q, %v), want ("1", true)`, v, ok)
	}
	if v, ok := s.Get("b"); !ok || v != "" {
		t.Errorf(`Get("b") = (%q, %v), want ("", true)`, v, ok)
	}
	s.Set("a", "2", 0)
	if v, _ := s.Get("a"); v != "2" {
		t.Errorf(`after overwrite Get("a") = %q, want "2"`, v)
	}
}

func TestExpiry(t *testing.T) {
	clk := newTestClock()
	s := NewStore(clk.Now)
	s.Set("short", "x", time.Second)
	s.Set("forever", "y", 0)
	s.Set("neg", "z", -time.Second) // ttl <= 0 means no expiry

	clk.Advance(999 * time.Millisecond)
	if _, ok := s.Get("short"); !ok {
		t.Fatalf(`"short" (ttl 1s) expired after only 999ms`)
	}
	clk.Advance(time.Millisecond)
	if _, ok := s.Get("short"); ok {
		t.Fatalf(`"short" (ttl 1s) still there after exactly 1s - it expires AT its deadline`)
	}
	clk.Advance(1000 * time.Hour)
	for _, k := range []string{"forever", "neg"} {
		if _, ok := s.Get(k); !ok {
			t.Errorf("%q has no TTL but expired", k)
		}
	}
}

func TestSetResetsTTL(t *testing.T) {
	clk := newTestClock()
	s := NewStore(clk.Now)
	s.Set("k", "v1", time.Second)
	s.Set("k", "v2", 0) // overwriting without TTL removes the old expiry
	clk.Advance(time.Minute)
	if v, ok := s.Get("k"); !ok || v != "v2" {
		t.Errorf(`Get("k") = (%q, %v), want ("v2", true): Set must replace the old expiry`, v, ok)
	}
	s.Set("k", "v3", 2*time.Second) // ... and a new TTL counts from now
	clk.Advance(1500 * time.Millisecond)
	if _, ok := s.Get("k"); !ok {
		t.Errorf("TTL must count from the time of Set, not from the first Set")
	}
}

func TestTTL(t *testing.T) {
	clk := newTestClock()
	s := NewStore(clk.Now)
	s.Set("a", "1", 10*time.Second)
	s.Set("b", "2", 0)
	clk.Advance(3 * time.Second)
	if d, ok := s.TTL("a"); !ok || d != 7*time.Second {
		t.Errorf(`TTL("a") = (%v, %v), want (7s, true)`, d, ok)
	}
	if d, ok := s.TTL("b"); !ok || d != 0 {
		t.Errorf(`TTL("b") = (%v, %v), want (0s, true) for a key without expiry`, d, ok)
	}
	if _, ok := s.TTL("missing"); ok {
		t.Errorf(`TTL("missing") reported found`)
	}
	clk.Advance(7 * time.Second)
	if _, ok := s.TTL("a"); ok {
		t.Errorf(`TTL("a") reported found after expiry`)
	}
}

func TestDelete(t *testing.T) {
	clk := newTestClock()
	s := NewStore(clk.Now)
	s.Set("a", "1", 0)
	s.Set("old", "2", time.Second)
	if !s.Delete("a") {
		t.Errorf(`Delete("a") = false, want true`)
	}
	if s.Delete("a") {
		t.Errorf(`second Delete("a") = true, want false`)
	}
	if _, ok := s.Get("a"); ok {
		t.Errorf(`Get("a") found a deleted key`)
	}
	clk.Advance(time.Second)
	if s.Delete("old") {
		t.Errorf(`Delete of an expired key = true, want false (it was already gone)`)
	}
}

func TestKeysAndSweep(t *testing.T) {
	clk := newTestClock()
	s := NewStore(clk.Now)
	if k := s.Keys(); k == nil || len(k) != 0 {
		t.Fatalf("Keys() on empty store = %#v, want []string{}", k)
	}
	for i, k := range []string{"pear", "apple", "fig", "kiwi"} {
		ttl := time.Duration(0)
		if i%2 == 0 {
			ttl = time.Second
		}
		s.Set(k, "x", ttl)
	}
	if got, want := s.Keys(), []string{"apple", "fig", "kiwi", "pear"}; !slices.Equal(got, want) {
		t.Fatalf("Keys() = %v, want %v (sorted)", got, want)
	}
	clk.Advance(time.Second)
	if got, want := s.Keys(), []string{"apple", "kiwi"}; !slices.Equal(got, want) {
		t.Fatalf("Keys() after expiry = %v, want %v", got, want)
	}
	if n := s.Sweep(); n != 2 {
		t.Errorf("Sweep() = %d, want 2", n)
	}
	if n := s.Sweep(); n != 0 {
		t.Errorf("second Sweep() = %d, want 0", n)
	}
	s.mu.RLock()
	stored := len(s.items)
	s.mu.RUnlock()
	if stored != 2 {
		t.Errorf("after Sweep the map holds %d entries, want 2 (expired ones must be removed from memory)", stored)
	}
}

func TestNilClockMeansRealTime(t *testing.T) {
	s := NewStore(nil)
	s.Set("k", "v", time.Hour)
	if _, ok := s.Get("k"); !ok {
		t.Fatal("NewStore(nil) store lost a key with a 1h TTL")
	}
}

func TestStoreConcurrency(t *testing.T) {
	clk := newTestClock()
	s := NewStore(clk.Now)
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 300 {
				k := fmt.Sprint("k", (g+i)%25)
				s.Set(k, "v", time.Duration(i%3)*time.Millisecond)
				s.Get(k)
				s.TTL(k)
				if i%7 == 0 {
					s.Delete(k)
					s.Keys()
				}
				if i%50 == 0 {
					clk.Advance(time.Millisecond)
					s.Sweep()
				}
			}
		})
	}
	wg.Wait()
}
