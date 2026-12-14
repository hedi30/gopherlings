package crawler

import "context"

// Fetcher downloads a page and returns the links found on it. In production
// this would do an HTTP GET and parse HTML; the tests use an in-memory fake.
// Accepting a small interface like this is what makes the crawler testable
// without a network. Implementations must be safe for concurrent use and
// should return promptly with ctx.Err() once ctx is done.
type Fetcher interface {
	Fetch(ctx context.Context, url string) (links []string, err error)
}

// Options configures a crawl.
type Options struct {
	// MaxDepth is how many links away from the start page to go.
	// 0 fetches only the start page. Negative values are treated as 0.
	MaxDepth int
	// Concurrency is the maximum number of Fetch calls in flight at once.
	// Values below 1 are treated as 1.
	Concurrency int
}

// Result is the outcome of fetching one page.
type Result struct {
	URL   string
	Depth int   // shortest link distance from the start page
	Err   error // non-nil if Fetch failed
}
