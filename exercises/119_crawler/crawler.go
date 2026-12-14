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

import "context"

// Crawl fetches start and everything reachable from it, up to opts.MaxDepth
// links away, with at most opts.Concurrency fetches in flight. Each URL is
// fetched at most once. Fetch errors do not stop the crawl; they are
// recorded in the Result.
//
// Crawl returns one Result per completed fetch, sorted by URL. If ctx is
// done, Crawl stops starting new fetches, waits for the running ones, and
// returns the results so far together with ctx.Err().
func Crawl(ctx context.Context, f Fetcher, start string, opts Options) ([]Result, error) {
	// TODO: clamp the options, then loop over levels; dedupe with a seen map;
	// sort the results by URL at the end.
	panic("TODO")
}

// fetchLevel fetches all urls concurrently, with at most conc fetches in
// flight, and waits for them to finish. It returns one Result per fetch that
// was actually started, and the links found on each page (in the same order
// as urls; nil for failed or skipped pages). Once ctx is done it starts no
// more fetches.
func fetchLevel(ctx context.Context, f Fetcher, urls []string, depth, conc int) ([]Result, [][]string) {
	// TODO: one goroutine per URL, gated by a semaphore; wg.Wait() before returning.
	panic("TODO")
}
