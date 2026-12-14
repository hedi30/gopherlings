// context.Context carries deadlines and cancellation across API boundaries.
// The conventions are strict, and every Go reviewer knows them:
//
//   - A function that does I/O, waits, or may take a while takes a
//     ctx context.Context as its FIRST parameter, named ctx:
//     func Fetch(ctx context.Context, url string) (...)
//   - Pass the ctx you were given down to everything you call. Don't
//     replace it with context.Background() in the middle of the stack:
//     that silently disconnects the caller's deadline.
//   - Don't store a ctx in a struct; pass it along per call.
//   - Long loops check ctx.Err() between steps, and waits select on
//     ctx.Done() next to whatever they are waiting for:
//
//	select {
//	case <-ctx.Done():
//		return ctx.Err()      // context.Canceled or context.DeadlineExceeded
//	case v := <-results:
//		...
//	}
//
// A bare time.Sleep cannot be interrupted - a cancelled request would keep
// sleeping. (A timer plus select can.)
//
// fetch_test.go expects context-aware versions of the functions below.

package fetch

import (
	"context"
	"fmt"
	"time"
)

// FetchFunc fetches one URL.
type FetchFunc func(ctx context.Context, url string) (string, error)

// FetchAll fetches urls one after another and returns the bodies fetched so
// far. It stops as soon as the context is cancelled.
func FetchAll(ctx context.Context, urls []string, fetch FetchFunc) ([]string, error) {
	var bodies []string
	for _, u := range urls {
		if err := ctx.Err(); err != nil {
			return bodies, err
		}
		body, err := fetch(ctx, u)
		if err != nil {
			return bodies, fmt.Errorf("fetch %s: %w", u, err)
		}
		bodies = append(bodies, body)
	}
	return bodies, nil
}

// Sleep pauses for d, or until ctx is done, whichever comes first. It
// returns ctx.Err() if the context ended the wait.
func Sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// Retry calls op up to attempts times, sleeping backoff between attempts,
// until it succeeds. It gives up early when ctx is done.
func Retry(ctx context.Context, attempts int, backoff time.Duration, op func(context.Context) error) error {
	var err error
	for i := range attempts {
		if err = op(ctx); err == nil {
			return nil
		}
		if i < attempts-1 {
			if serr := Sleep(ctx, backoff); serr != nil {
				return serr
			}
		}
	}
	return err
}
