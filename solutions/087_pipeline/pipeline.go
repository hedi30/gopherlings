// A PIPELINE is a chain of stages connected by channels. Each stage is a
// function that takes an input channel and returns an output channel:
//
//	func Square(in <-chan int) <-chan int   // reads in, writes squares
//
// Each stage owns its output: it starts a goroutine, sends, and closes the
// output when its input runs dry. Closing ripples down the chain like a
// row of dominoes, so every range loop ends on its own.
//
// FAN-OUT: start several copies of a slow stage reading the same input.
// FAN-IN:  merge their outputs back into one channel.
//
//	        ┌─► Square ─┐
//	Gen ────┼─► Square ─┼──► Merge ──► sum
//	        └─► Square ─┘
//
// Merge is where people slip up. It has one forwarding goroutine per
// input, but only ONE output channel, which must be closed exactly once,
// and only after the LAST forwarder is done. Close it too early and the
// consumer stops reading while others are still sending: their next send
// panics ("send on closed channel"), and so does the next close.
//
// Gen and Square are done. Fix Merge. (Hint: you met the tool for
// "wait until N goroutines finish" at the start of this chapter.)

package pipeline

import "sync"

// Gen sends nums on the returned channel, then closes it.
func Gen(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

// Square sends the square of every value from in, and closes its output
// once in is closed.
func Square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- n * n
		}
	}()
	return out
}

// Merge forwards every value from all inputs to one output channel, which
// is closed once all inputs are closed and drained.
func Merge(inputs ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	for _, in := range inputs {
		wg.Go(func() {
			for v := range in {
				out <- v
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

// SumOfSquares returns 1² + 2² + ... + n², squaring in `workers` parallel
// Square stages.
func SumOfSquares(n, workers int) int {
	nums := make([]int, n)
	for i := range nums {
		nums[i] = i + 1
	}
	src := Gen(nums...)

	squarers := make([]<-chan int, workers)
	for i := range squarers {
		squarers[i] = Square(src) // fan out: all read from the same src
	}

	total := 0
	for v := range Merge(squarers...) { // fan in
		total += v
	}
	return total
}
