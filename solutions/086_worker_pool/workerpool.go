// One goroutine per item is fine for 10 items. For 10 million, or when
// each item hits a database, you want a fixed number of WORKERS pulling
// jobs off a shared channel:
//
//	jobs ──► worker 1 ──┐
//	     ├─► worker 2 ──┼──► results ──► collector
//	     └─► worker 3 ──┘
//
// Several goroutines can receive from the same channel; each value goes to
// exactly one of them. When jobs is closed, every worker's range loop ends.
//
// The tricky part is closing `results`. It must be closed exactly once,
// after ALL workers are done sending. "Wait, then close" is right, but
// WHERE you wait matters. Think about who is blocked on whom:
//   - the workers block on `results <- r` until someone receives,
//   - the receiving loop is at the bottom of Map, after wg.Wait(),
//   - wg.Wait() waits for workers that can never finish...
//
// The standard fix: wait and close in their own little goroutine, so the
// caller can start collecting right away.
//
// Map currently deadlocks. Fix it. (It also runs with -race.)

package workerpool

import "sync"

type result struct {
	index int
	value int
}

// Map applies f to every input using exactly `workers` goroutines and
// returns the outputs in the same order as the inputs.
func Map(inputs []int, workers int, f func(int) int) []int {
	jobs := make(chan int) // indexes into inputs
	results := make(chan result)

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for i := range jobs {
				results <- result{i, f(inputs[i])}
			}
		})
	}

	// Feed the jobs, then close the channel so the workers' loops end.
	go func() {
		for i := range inputs {
			jobs <- i
		}
		close(jobs)
	}()

	// Close results once every worker has returned.
	go func() {
		wg.Wait()
		close(results)
	}()

	out := make([]int, len(inputs))
	for r := range results {
		out[r.index] = r.value
	}
	return out
}
