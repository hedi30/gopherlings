// Add/Done/Wait works, but it is easy to get wrong. The classic bug is
// calling wg.Add inside the new goroutine:
//
//	go func() {
//		wg.Add(1) // too late! main may already be sitting in wg.Wait()
//		...
//	}()
//
// The goroutine might not even have started when main reaches wg.Wait().
// The counter is still 0, so Wait returns at once and main reads results
// that nobody has written yet. Since Go 1.25, `go vet` flags this mistake.
//
// Go 1.25 also added a method that makes the whole dance a one-liner:
//
//	wg.Go(func() {
//		work() // Add(1) before starting, Done() when it returns: all handled
//	})
//
// Prefer wg.Go in new code. You will see Add/Done everywhere in older
// codebases, so recognise both.
//
// This exercise runs its tests with the race detector (go test -race),
// which catches unsynchronised memory access while the program runs.
// Fix Lengths so vet and the tests are happy.

package waitgroup

import (
	"sync"
	"unicode/utf8"
)

// Lengths returns the number of characters (runes) in each word, computed
// in parallel: one goroutine per word.
func Lengths(words []string) []int {
	out := make([]int, len(words))
	var wg sync.WaitGroup
	for i, w := range words {
		go func() {
			wg.Add(1)
			defer wg.Done()
			out[i] = utf8.RuneCountInString(w)
		}()
	}
	wg.Wait()
	return out
}
