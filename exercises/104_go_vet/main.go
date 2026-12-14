// The compiler checks that your program is valid Go. `go vet` checks that
// it is probably what you MEANT. It catches mistakes that compile fine:
//
//   - Printf verbs that don't match their arguments: %d given a string.
//   - Println given a format string ("%d" printed literally).
//   - Copying a value that contains a sync.Mutex (a value receiver does
//     that!). The copy has its own lock, so the original is unprotected.
//   - Code after a return that can never run.
//   - Bad struct tags, unkeyed fields in composite literals of other
//     packages' structs, odd slog key/value pairs, and more.
//
// `go test` runs a subset of vet automatically, and CI in most Go projects
// runs the full `go vet ./...` on every PR. Treat its findings as errors.
//
// The runner runs vet first; read its messages and fix each finding.
// When vet is happy, check the output too.

package main

import (
	"fmt"
	"sort"
	"sync"
)

// Counter counts visits per name. It is safe for concurrent use.
type Counter struct {
	mu   sync.Mutex
	hits map[string]int
}

// Hit records one visit by name.
func (c Counter) Hit(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.hits[name]++
}

// Snapshot returns a copy of the current counts.
func (c *Counter) Snapshot() map[string]int {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]int, len(c.hits))
	for k, v := range c.hits {
		out[k] = v
	}
	return out
}

func status(total int) string {
	if total > 2 {
		return "busy"
		fmt.Println("that's a lot of visits!")
	}
	return "quiet"
}

func main() {
	c := &Counter{hits: map[string]int{}}
	var wg sync.WaitGroup
	for _, name := range []string{"ada", "bob", "ada"} {
		wg.Go(func() { c.Hit(name) })
	}
	wg.Wait()

	counts := c.Snapshot()
	names := make([]string, 0, len(counts))
	total := 0
	for name, n := range counts {
		names = append(names, name)
		total += n
	}
	sort.Strings(names)
	for _, name := range names {
		fmt.Printf("%d: %s visits\n", name, counts[name])
	}
	fmt.Println("total: %d", total)
	fmt.Println("status:", status(total))
}
