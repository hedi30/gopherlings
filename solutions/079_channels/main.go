// "Don't communicate by sharing memory; share memory by communicating."
// Channels are typed pipes that goroutines use to talk to each other:
//
//	ch := make(chan int) // unbuffered channel of ints
//	ch <- 42             // send: blocks until another goroutine receives
//	v := <-ch            // receive: blocks until another goroutine sends
//
// An UNBUFFERED channel is a handoff: sender and receiver must meet, like
// Rust's sync_channel(0). Everything the sender did before the send is
// guaranteed visible to the receiver after the receive.
//
// A BUFFERED channel has a queue:
//
//	q := make(chan string, 2) // sends only block once 2 values are waiting
//
// If every goroutine is blocked on a channel, nobody can ever wake up, and
// the runtime kills the program with:
//
//	fatal error: all goroutines are asleep - deadlock!
//
// Run this program: it deadlocks. Twice, in fact. Find out why and fix
// both spots WITHOUT changing the order of the println calls.

package main

import "fmt"

// ponger receives the ball, prints it, and hits it back (one higher).
func ponger(ping <-chan int, pong chan<- int) {
	for range 3 {
		n := <-ping
		fmt.Println("pong got", n)
		pong <- n + 1
	}
}

func main() {
	ping := make(chan int)
	pong := make(chan int)

	go ponger(ping, pong)

	ball := 0
	for range 3 {
		ping <- ball + 1
		ball = <-pong
		fmt.Println("ping got", ball)
	}

	// A little mailbox: main posts two notes to itself, then reads them.
	// No other goroutine is involved here.
	mailbox := make(chan string, 2)
	mailbox <- "game over"
	mailbox <- "final score: " + fmt.Sprint(ball)
	fmt.Println(<-mailbox)
	fmt.Println(<-mailbox)
}
