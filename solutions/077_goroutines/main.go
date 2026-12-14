// Welcome to concurrency, Go's party trick! ʕ◔ϖ◔ʔ
//
// Put `go` in front of a function call and it runs in a new goroutine,
// concurrently with everything else:
//
//	go fmt.Println("hi from somewhere else")
//
// Goroutines are cheap (a few KB of stack that grows as needed), and the
// runtime multiplexes them onto OS threads, so spawning 100,000 is fine.
// Unlike Rust's thread::spawn, `go` gives you NO handle to join on.
//
// That leads to the #1 beginner surprise: when main returns, the program
// exits. Right away. Goroutines that are still running are simply killed.
//
// The usual way to wait is sync.WaitGroup, a concurrent counter:
//
//	var wg sync.WaitGroup
//	wg.Add(1)            // one more goroutine to wait for (BEFORE `go`!)
//	go func() {
//		defer wg.Done()  // -1 when this goroutine finishes
//		work()
//	}()
//	wg.Wait()            // blocks until the counter is back to 0
//
// Good news for closures: since Go 1.22 every loop iteration gets its own
// copy of the loop variables, so capturing i and w below is safe. (Old blog
// posts write `i := i` inside the loop; you no longer need that.)
//
// This program shouts every word in parallel, but main prints the results
// without waiting for them. Use the WaitGroup that is already declared.

package main

import (
	"fmt"
	"strings"
	"sync"
)

func shout(s string) string {
	return strings.ToUpper(s) + "!"
}

func main() {
	words := []string{"ready", "set", "go"}
	results := make([]string, len(words))

	var wg sync.WaitGroup

	for i, w := range words {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = shout(w)
		}()
	}
	wg.Wait()

	// Each goroutine writes only its own slot of results. Once they have
	// ALL finished, main may safely read the whole slice.
	fmt.Println(strings.Join(results, " "))
}
