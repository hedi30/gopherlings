// A sender can close a channel to say "no more values are coming":
//
//	close(ch)
//
// After that, receives still drain any buffered values, then return the
// zero value immediately. The two-value form tells you which you got:
//
//	v, ok := <-ch // ok == false: closed and empty
//
// Most of the time you just range over the channel. The loop ends when
// the channel is closed and drained:
//
//	for v := range ch { ... }
//
// Rules of thumb that keep you out of trouble:
//   - The SENDER closes, never the receiver. Sending on a closed channel
//     panics, and so does closing it twice.
//   - Closing is optional for garbage collection, but required if a
//     receiver ranges over the channel, or that receiver waits forever.
//   - len(ch) is how many values are buffered RIGHT NOW. On an unbuffered
//     channel it is always 0. It is almost never what you want.
//
// Notice the directional types: Countdown returns a `<-chan int`, a
// receive-only channel, so callers cannot send on it or close it.
//
// Fix Countdown and Sum.

package closerange

// Countdown sends n, n-1, ..., 1 on the returned channel and then closes it.
func Countdown(n int) <-chan int {
	ch := make(chan int)
	go func() {
		for i := n; i > 0; i-- {
			ch <- i
		}
		// TODO: tell the receiver we are done
	}()
	return ch
}

// Sum adds up every value received from ch until ch is closed.
func Sum(ch <-chan int) int {
	total := 0
	for i := 0; i < len(ch); i++ {
		total += <-ch
	}
	return total
}
