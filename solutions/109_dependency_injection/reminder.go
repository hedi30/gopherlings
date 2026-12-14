// How do you test code that calls time.Now() or prints to os.Stdout? You
// can't control the first or easily capture the second. A common shortcut
// is a package-level variable:
//
//	var now = time.Now    // tests overwrite it... and must restore it,
//	                      // and can't run in parallel, and other packages
//	                      // never know it exists.
//
// Real codebases prefer DEPENDENCY INJECTION, which in Go is no framework,
// just passing things in:
//
//	type Notifier struct {
//		now func() time.Time   // or a tiny Clock interface
//		out io.Writer          // os.Stdout in main, a bytes.Buffer in tests
//	}
//
// The caller decides: main passes time.Now and os.Stdout, the test passes a
// fixed time and a buffer. Same idea for databases, HTTP clients, loggers:
// pass them in, ideally as small interfaces. (For tests that need time to
// really pass, Go 1.25 added testing/synctest with a fake clock.)
//
// reminder_test.go builds a Notifier with
//
//	NewNotifier(now func() time.Time, out io.Writer)
//
// Refactor Notifier so it uses what it is given instead of the globals.

package reminder

import (
	"fmt"
	"io"
	"time"
)

// Task is something to do before a deadline.
type Task struct {
	Title string
	Due   time.Time
}

// Notifier reports tasks that are due soon.
type Notifier struct {
	now func() time.Time
	out io.Writer
}

// NewNotifier returns a Notifier that reads the time from now and writes
// its report to out. In production: NewNotifier(time.Now, os.Stdout).
func NewNotifier(now func() time.Time, out io.Writer) *Notifier {
	return &Notifier{now: now, out: out}
}

// Notify writes one line for every task that is due within the next 24
// hours (and not overdue yet), and returns how many it reported.
func (n *Notifier) Notify(tasks []Task) int {
	now := n.now()
	count := 0
	for _, t := range tasks {
		left := t.Due.Sub(now)
		if left > 0 && left <= 24*time.Hour {
			fmt.Fprintf(n.out, "due soon: %s (in %v)\n", t.Title, left)
			count++
		}
	}
	return count
}
