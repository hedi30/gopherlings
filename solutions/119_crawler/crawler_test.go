package crawler

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

var errNotFound = errors.New("404 not found")

// fakeFetcher serves pages from a map and records what happened.
type fakeFetcher struct {
	pages map[string][]string
	// hook, if set, runs at the start of every Fetch (while counted in flight).
	hook func(ctx context.Context, url string) error

	mu          sync.Mutex
	calls       map[string]int
	inFlight    int
	maxInFlight int
}

func newFake(pages map[string][]string) *fakeFetcher {
	return &fakeFetcher{pages: pages, calls: map[string]int{}}
}

func (f *fakeFetcher) Fetch(ctx context.Context, url string) ([]string, error) {
	f.mu.Lock()
	f.calls[url]++
	f.inFlight++
	f.maxInFlight = max(f.maxInFlight, f.inFlight)
	f.mu.Unlock()
	defer func() {
		f.mu.Lock()
		f.inFlight--
		f.mu.Unlock()
	}()

	if f.hook != nil {
		if err := f.hook(ctx, url); err != nil {
			return nil, err
		}
	}
	links, ok := f.pages[url]
	if !ok {
		return nil, errNotFound
	}
	return links, nil
}

func (f *fakeFetcher) snapshot() (calls map[string]int, inFlight, maxInFlight int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	calls = make(map[string]int, len(f.calls))
	for k, v := range f.calls {
		calls[k] = v
	}
	return calls, f.inFlight, f.maxInFlight
}

// summary renders results as "url@depth" (plus "!" for errors), in order.
func summary(rs []Result) string {
	var parts []string
	for _, r := range rs {
		s := fmt.Sprintf("%s@%d", r.URL, r.Depth)
		if r.Err != nil {
			s += "!"
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, " ")
}

func TestStartOnly(t *testing.T) {
	f := newFake(map[string][]string{"a": {"b"}, "b": nil})
	got, err := Crawl(context.Background(), f, "a", Options{MaxDepth: 0, Concurrency: 2})
	if err != nil {
		t.Fatalf("Crawl error: %v", err)
	}
	if s := summary(got); s != "a@0" {
		t.Errorf("MaxDepth 0: results %q, want %q", s, "a@0")
	}
	if calls, _, _ := f.snapshot(); calls["b"] != 0 {
		t.Errorf("MaxDepth 0 fetched b")
	}
}

func TestDepthLimit(t *testing.T) {
	f := newFake(map[string][]string{
		"a": {"b"}, "b": {"c"}, "c": {"d"}, "d": {"e"}, "e": nil,
	})
	got, err := Crawl(context.Background(), f, "a", Options{MaxDepth: 2, Concurrency: 4})
	if err != nil {
		t.Fatalf("Crawl error: %v", err)
	}
	if s, want := summary(got), "a@0 b@1 c@2"; s != want {
		t.Errorf("results %q, want %q", s, want)
	}
	if calls, _, _ := f.snapshot(); calls["d"] != 0 {
		t.Errorf("d is 3 links away but was fetched with MaxDepth 2")
	}
}

func TestNegativeOptionsAreClamped(t *testing.T) {
	f := newFake(map[string][]string{"a": {"b"}, "b": nil})
	got, err := Crawl(context.Background(), f, "a", Options{MaxDepth: -5, Concurrency: -1})
	if err != nil {
		t.Fatalf("Crawl error: %v", err)
	}
	if s := summary(got); s != "a@0" {
		t.Errorf("MaxDepth -5: results %q, want %q", s, "a@0")
	}
}

func TestDedupeAndShortestDepth(t *testing.T) {
	// A diamond with cycles: everything links back to the start, and
	// "shared" is reachable at depth 1 (directly) and 2 (via x and y).
	f := newFake(map[string][]string{
		"start":  {"x", "y", "shared", "start"},
		"x":      {"shared", "start", "z"},
		"y":      {"shared", "x", "z"},
		"shared": {"start", "shared"},
		"z":      {"start", "x"},
	})
	for range 20 { // repeat: scheduling differs between runs
		got, err := Crawl(context.Background(), f, "start", Options{MaxDepth: 10, Concurrency: 3})
		if err != nil {
			t.Fatalf("Crawl error: %v", err)
		}
		if s, want := summary(got), "shared@1 start@0 x@1 y@1 z@2"; s != want {
			t.Fatalf("results %q, want %q (sorted by URL, shortest depths)", s, want)
		}
	}
	calls, _, _ := f.snapshot()
	for u, n := range calls {
		if n != 20 {
			t.Errorf("%q fetched %d times in 20 crawls, want exactly once per crawl", u, n)
		}
	}
}

func TestErrorsAreRecorded(t *testing.T) {
	f := newFake(map[string][]string{
		"home":  {"broken", "ok"},
		"ok":    {"deep"},
		"deep":  nil,
		"other": nil,
	})
	got, err := Crawl(context.Background(), f, "home", Options{MaxDepth: 5, Concurrency: 2})
	if err != nil {
		t.Fatalf("Crawl returned %v; fetch errors belong in the results, not in Crawl's error", err)
	}
	if s, want := summary(got), "broken@1! deep@2 home@0 ok@1"; s != want {
		t.Fatalf("results %q, want %q", s, want)
	}
	if !errors.Is(got[0].Err, errNotFound) {
		t.Errorf("broken page Err = %v, want the fetcher's error", got[0].Err)
	}
}

func TestStartFails(t *testing.T) {
	got, err := Crawl(context.Background(), newFake(nil), "nowhere", Options{MaxDepth: 3, Concurrency: 1})
	if err != nil {
		t.Fatalf("Crawl error: %v", err)
	}
	if s := summary(got); s != "nowhere@0!" {
		t.Errorf("results %q, want %q", s, "nowhere@0!")
	}
}

func TestConcurrencyLimit(t *testing.T) {
	pages := map[string][]string{}
	var kids []string
	for i := range 40 {
		u := fmt.Sprintf("p%02d", i)
		kids = append(kids, u)
		pages[u] = nil
	}
	pages["root"] = kids
	f := newFake(pages)
	f.hook = func(ctx context.Context, url string) error {
		time.Sleep(time.Millisecond) // give other fetches a chance to overlap
		return nil
	}
	got, err := Crawl(context.Background(), f, "root", Options{MaxDepth: 1, Concurrency: 4})
	if err != nil {
		t.Fatalf("Crawl error: %v", err)
	}
	if len(got) != 41 {
		t.Fatalf("got %d results, want 41", len(got))
	}
	if _, _, maxIn := f.snapshot(); maxIn > 4 {
		t.Errorf("up to %d fetches were in flight at once, want at most 4", maxIn)
	}
}

func TestActuallyConcurrent(t *testing.T) {
	// The three children only succeed if all three are in flight at the
	// same time. A crawler that fetches one page after another fails here.
	f := newFake(map[string][]string{"root": {"a", "b", "c"}, "a": nil, "b": nil, "c": nil})
	var mu sync.Mutex
	arrived := 0
	allHere := make(chan struct{})
	f.hook = func(ctx context.Context, url string) error {
		if url == "root" {
			return nil
		}
		mu.Lock()
		arrived++
		if arrived == 3 {
			close(allHere)
		}
		mu.Unlock()
		select {
		case <-allHere:
			return nil
		case <-time.After(2 * time.Second):
			return errors.New("timed out waiting for the other fetches: are they running concurrently?")
		}
	}
	got, err := Crawl(context.Background(), f, "root", Options{MaxDepth: 1, Concurrency: 3})
	if err != nil {
		t.Fatalf("Crawl error: %v", err)
	}
	for _, r := range got {
		if r.Err != nil {
			t.Errorf("%s: %v", r.URL, r.Err)
		}
	}
}

func TestCancel(t *testing.T) {
	f := newFake(map[string][]string{
		"root": {"slow", "fast"},
		"slow": {"never"},
		"fast": {"never"},
	})
	started := make(chan struct{})
	f.hook = func(ctx context.Context, url string) error {
		if url != "slow" {
			return nil
		}
		close(started)
		<-ctx.Done() // a well-behaved fetcher gives up when ctx is done
		return ctx.Err()
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		<-started
		cancel()
	}()

	type out struct {
		res []Result
		err error
	}
	done := make(chan out, 1)
	go func() {
		res, err := Crawl(ctx, f, "root", Options{MaxDepth: 5, Concurrency: 2})
		done <- out{res, err}
	}()

	select {
	case o := <-done:
		if !errors.Is(o.err, context.Canceled) {
			t.Errorf("Crawl error = %v, want context.Canceled", o.err)
		}
		if s := summary(o.res); !strings.HasPrefix(s, "root@0") && !strings.Contains(s, " root@0") {
			t.Errorf("partial results %q do not include the finished start page", s)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Crawl did not return after the context was canceled")
	}
	calls, inFlight, _ := f.snapshot()
	if inFlight != 0 {
		t.Errorf("%d fetches still running after Crawl returned: wait for them before returning", inFlight)
	}
	if calls["never"] != 0 {
		t.Errorf("Crawl started a new level after the context was canceled")
	}
}

func TestAlreadyCanceled(t *testing.T) {
	f := newFake(map[string][]string{"a": nil})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err := Crawl(ctx, f, "a", Options{MaxDepth: 1, Concurrency: 1})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Crawl(canceled ctx) error = %v, want context.Canceled", err)
	}
	if calls, _, _ := f.snapshot(); calls["a"] != 0 || len(got) != 0 {
		t.Errorf("Crawl(canceled ctx) fetched something: results %q", summary(got))
	}
}
