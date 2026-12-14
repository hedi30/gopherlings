// Waiting forever is rarely OK in real programs. select makes timeouts easy:
//
//	select {
//	case v := <-result:
//		use(v)
//	case <-time.After(2 * time.Second):
//		return errors.New("too slow")
//	}
//
// time.After returns a channel that receives once after the duration.
//
// In real codebases you will mostly see the context package doing this job.
// A context carries a deadline (or a cancel signal) through a call chain:
//
//	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
//	defer cancel() // always release the context's resources
//	...
//	case <-ctx.Done(): // closed when the deadline passes or someone cancels
//		return ctx.Err() // context.DeadlineExceeded or context.Canceled
//
// Now the sneaky part. After a timeout, nobody receives from `result` any
// more. If the worker goroutine later tries `result <- v` on an UNBUFFERED
// channel, it blocks forever: a goroutine leak. Leaked goroutines are never
// collected; in a server they pile up until you run out of memory.
// A buffer of 1 lets the worker drop its value off and exit, even if
// nobody ever picks it up.
//
// Fix Within and Await: add the missing select cases and plug the leaks.

package timeouts

import (
	"context"
	"errors"
	"time"
)

// ErrTimeout is returned by Within when the work takes too long.
var ErrTimeout = errors.New("timed out")

// Within runs work in a new goroutine and waits at most d for its result.
func Within(d time.Duration, work func() int) (int, error) {
	result := make(chan int, 1)
	go func() {
		result <- work()
	}()

	select {
	case v := <-result:
		return v, nil
	case <-time.After(d): // give up after d
		return 0, ErrTimeout
	}
}

// Await runs work in a new goroutine and waits for its result until ctx
// is done. In that case it returns ctx's error.
func Await(ctx context.Context, work func() int) (int, error) {
	result := make(chan int, 1)
	go func() {
		result <- work()
	}()

	select {
	case v := <-result:
		return v, nil
	case <-ctx.Done(): // stop waiting when ctx is done
		return 0, ctx.Err()
	}
}
