// A very common shape: start N tasks in parallel, and if ANY of them fails,
// cancel the rest and report that first error. Real projects use
// golang.org/x/sync/errgroup for this:
//
//	g, ctx := errgroup.WithContext(ctx)
//	for _, u := range urls {
//		g.Go(func() error { return fetch(ctx, u) })
//	}
//	err := g.Wait() // first non-nil error; ctx is cancelled at that moment
//
// Here you build a small errgroup from the standard library. The pieces:
//
//   - sync.WaitGroup to wait for every task.
//   - sync.Once to keep only the FIRST error. Later errors are usually
//     just "context canceled" echoes of the first one, so they don't matter.
//   - context.WithCancelCause: like WithCancel, but cancel(err) also
//     records WHY. Anyone can ask with context.Cause(ctx).
//
// Group.Go below writes g.err from many goroutines at once (a data race,
// and the last error wins instead of the first), and it never cancels the
// other tasks, which are left waiting on a ctx that is never done.
// Fix Group.Go. (Runs with -race.)

package firsterror

import (
	"context"
	"sync"
)

// Group runs tasks concurrently. The first task that returns an error
// cancels the group's context, and Wait returns that error.
type Group struct {
	wg     sync.WaitGroup
	once   sync.Once
	err    error // the first error, set at most once
	cancel context.CancelCauseFunc
}

// WithContext returns a new Group and a context derived from ctx that is
// cancelled when a task fails or when Wait returns.
func WithContext(ctx context.Context) (*Group, context.Context) {
	ctx, cancel := context.WithCancelCause(ctx)
	return &Group{cancel: cancel}, ctx
}

// Go runs task in a new goroutine.
func (g *Group) Go(task func() error) {
	g.wg.Go(func() {
		if err := task(); err != nil {
			g.once.Do(func() {
				g.err = err
				g.cancel(err)
			})
		}
	})
}

// Wait blocks until every task has returned, then returns the first error
// (or nil if all tasks succeeded).
func (g *Group) Wait() error {
	g.wg.Wait()
	g.cancel(g.err)
	return g.err
}
