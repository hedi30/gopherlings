// "Make the zero value useful" is a Go proverb. A well-designed type works
// right after `var x T`, with no constructor needed. The standard library
// is full of these:
//
//	var buf bytes.Buffer   // an empty buffer, ready for WriteString
//	var mu sync.Mutex      // an unlocked mutex
//	var sb strings.Builder // ready to build
//
// They compose. A struct whose fields are all zero-value-useful is itself
// zero-value-useful:
//
//	type SafeLog struct {
//		mu  sync.Mutex   // a value, not a pointer!
//		buf bytes.Buffer
//	}
//
// Making those fields POINTERS ruins it: the zero value of *sync.Mutex is
// nil, and calling Lock on a nil mutex panics. So does writing to a nil
// *bytes.Buffer.
//
// One catch: once a struct contains a Mutex it must not be copied (the
// copy would have its own lock). Use pointer receivers. `go vet` checks
// this for you (the "copylocks" check).
//
// The tests use `var l Logger` from many goroutines at once (under the
// race detector). Make the zero Logger work.

package logger

import (
	"bytes"
	"sync"
)

// Logger collects log lines. It is safe for concurrent use, and its zero
// value is ready to use.
type Logger struct {
	mu    *sync.Mutex
	buf   *bytes.Buffer
	lines int
}

// Log appends msg and a newline.
func (l *Logger) Log(msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.buf.WriteString(msg)
	l.buf.WriteByte('\n')
	l.lines++
}

// Lines reports how many lines were logged.
func (l *Logger) Lines() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.lines
}

// String returns everything logged so far.
func (l *Logger) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.String()
}
