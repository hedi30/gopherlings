// Quiz time! Put the whole chapter together. ʕ•ᴥ•ʔ
//
// DownloadAll below works, but it fetches one URL at a time. Rewrite it
// into a concurrent downloader that real services would be happy with:
//
//  1. Bounded: at most `limit` fetches run at the same time (and a limit
//     below 1 means 1). The tests check that it really uses all `limit`
//     slots, so no secretly-sequential solutions!
//  2. Ordered: results[i] is the body of urls[i].
//  3. Fail fast: when a fetch fails, cancel the fetches still running,
//     start no new ones, and return that FIRST error, wrapped like
//     fmt.Errorf("fetch %s: %w", url, err). Results are nil on error.
//  4. Cancellable: if the caller's ctx is cancelled, return promptly with
//     an error that wraps ctx's error.
//  5. No leaks: when DownloadAll returns, every fetch it started has
//     returned too.
//
// Tools you might reach for: a buffered channel as a semaphore
// (`sem <- struct{}{}` to take a slot, `<-sem` to give it back),
// sync.WaitGroup, sync.Once, context.WithCancelCause or WithCancel,
// select on ctx.Done(). Or a worker pool fed from a jobs channel. Both
// designs work; pick the one you like.
//
// Note the Fetcher interface and FetcherFunc adapter: the same pattern as
// http.Handler and http.HandlerFunc. Small interfaces make testing with a
// fake easy, which is exactly what the tests do.

package downloader

import (
	"context"
	"fmt"
)

// Fetcher fetches the body of one URL. Fetch must return promptly, with
// ctx's error, once ctx is cancelled.
type Fetcher interface {
	Fetch(ctx context.Context, url string) ([]byte, error)
}

// FetcherFunc lets an ordinary function be used as a Fetcher.
type FetcherFunc func(ctx context.Context, url string) ([]byte, error)

// Fetch calls f(ctx, url).
func (f FetcherFunc) Fetch(ctx context.Context, url string) ([]byte, error) {
	return f(ctx, url)
}

// DownloadAll fetches every URL with at most limit fetches in flight and
// returns the bodies in the same order as urls. See the rules above.
func DownloadAll(ctx context.Context, f Fetcher, urls []string, limit int) ([][]byte, error) {
	results := make([][]byte, len(urls))
	for i, u := range urls {
		body, err := f.Fetch(ctx, u)
		if err != nil {
			return nil, fmt.Errorf("fetch %s: %w", u, err)
		}
		results[i] = body
	}
	return results, nil
}
