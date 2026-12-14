// Go has no way to kill a goroutine from the outside. A goroutine stops
// only when its function returns, so long-running goroutines must be
// ASKED to stop, and must listen for the request. That request is a
// context.Context, by convention the first parameter, named ctx:
//
//	ctx, cancel := context.WithCancel(parent)
//	defer cancel()           // cancel when we are done, whatever happens
//	go produce(ctx, out)
//
//	// inside produce: never block on a send without also watching ctx
//	select {
//	case out <- v:
//	case <-ctx.Done():       // closed once cancel() is called
//		return
//	}
//
// A goroutine blocked forever on `out <- v` because its reader went away
// is a LEAK. It holds its stack and everything it references until the
// process dies. Real servers have died of a few leaked goroutines per
// request.
//
// Context is a tree: cancelling a parent cancels every context derived
// from it (WithCancel, WithTimeout, WithDeadline...), so one cancel at the
// top of a request stops all the work beneath it.
//
// Fix FirstN (it does not even compile yet) and make Naturals stop and
// close its channel when ctx is cancelled.

package cancel

import "context"

// Naturals sends 1, 2, 3, ... on the returned channel until ctx is
// cancelled. Then it closes the channel and its goroutine exits.
func Naturals(ctx context.Context) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := 1; ; n++ {
			select {
			case out <- n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// FirstN returns the first n natural numbers, using Naturals, and makes
// sure the Naturals goroutine is stopped before returning.
func FirstN(n int) []int {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var got []int
	for v := range Naturals(ctx) {
		got = append(got, v)
		if len(got) == n {
			break
		}
	}
	return got
}
