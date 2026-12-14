// The Go tour ends with a famous exercise: a concurrent web crawler. This is
// the grown-up version, with everything a production crawler needs:
//
//   - bounded concurrency: never more than N fetches at once. A buffered
//     channel makes a perfect counting semaphore:
//
//     sem := make(chan struct{}, n)
//     sem <- struct{}{}        // acquire (blocks while n are taken)
//     <-sem                    // release
//
//   - dedupe: every URL is fetched at most once, even with cycles.
//   - depth limit, and correct depths: a page's depth is its SHORTEST link
//     distance from the start.
//   - cancellation: when ctx is done, start no new fetches, wait for the
//     running ones, and return ctx.Err().
//   - no data races, no leaked goroutines (tests run with -race).
//
// The simplest design that gets all of this right is breadth-first, one
// level at a time: fetch every URL of depth d concurrently (bounded by the
// semaphore), wait for all of them (sync.WaitGroup), then build level d+1
// from the new, unseen links. Because a whole level finishes before the
// next starts, the first time you see a URL is at its shortest depth.
//
// Read README.md, then implement Crawl and fetchLevel.

package crawler

import (
	"cmp"
	"context"
	"slices"
	"sync"
)

// Crawl fetches start and everything reachable from it, up to opts.MaxDepth
// links away, with at most opts.Concurrency fetches in flight. Each URL is
// fetched at most once. Fetch errors do not stop the crawl; they are
// recorded in the Result.
//
// Crawl returns one Result per completed fetch, sorted by URL. If ctx is
// done, Crawl stops starting new fetches, waits for the running ones, and
// returns the results so far together with ctx.Err().
func Crawl(ctx context.Context, f Fetcher, start string, opts Options) ([]Result, error) {
	conc := max(1, opts.Concurrency)
	maxDepth := max(0, opts.MaxDepth)

	seen := map[string]bool{start: true}
	var results []Result
	level := []string{start}
	for depth := 0; len(level) > 0 && ctx.Err() == nil; depth++ {
		res, links := fetchLevel(ctx, f, level, depth, conc)
		results = append(results, res...)
		if depth == maxDepth {
			break
		}
		var next []string
		for _, ls := range links {
			for _, u := range ls {
				if !seen[u] {
					seen[u] = true
					next = append(next, u)
				}
			}
		}
		level = next
	}
	slices.SortFunc(results, func(a, b Result) int { return cmp.Compare(a.URL, b.URL) })
	return results, ctx.Err()
}

// fetchLevel fetches all urls concurrently, with at most conc fetches in
// flight, and waits for them to finish. It returns one Result per fetch that
// was actually started, and the links found on each page (in the same order
// as urls; nil for failed or skipped pages). Once ctx is done it starts no
// more fetches.
func fetchLevel(ctx context.Context, f Fetcher, urls []string, depth, conc int) ([]Result, [][]string) {
	var (
		wg      sync.WaitGroup
		sem     = make(chan struct{}, conc)
		results = make([]Result, len(urls))
		started = make([]bool, len(urls))
		links   = make([][]string, len(urls))
	)
loop:
	for i, u := range urls {
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			break loop
		}
		if ctx.Err() != nil { // both cases may be ready; select picks randomly
			<-sem
			break
		}
		started[i] = true
		wg.Go(func() {
			defer func() { <-sem }()
			ls, err := f.Fetch(ctx, u)
			// Each goroutine writes only its own index: no mutex needed.
			results[i] = Result{URL: u, Depth: depth, Err: err}
			if err == nil {
				links[i] = ls
			}
		})
	}
	wg.Wait()

	var done []Result
	for i, ok := range started {
		if ok {
			done = append(done, results[i])
		}
	}
	return done, links
}
