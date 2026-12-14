package logger

import (
	"strings"
	"sync"
	"testing"
)

func TestZeroValue(t *testing.T) {
	var l Logger
	l.Log("hello")
	l.Log("world")
	if got, want := l.String(), "hello\nworld\n"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if got := l.Lines(); got != 2 {
		t.Errorf("Lines() = %d, want 2", got)
	}
}

func TestConcurrent(t *testing.T) {
	var l Logger
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { l.Log("x") })
	}
	wg.Wait()
	if got := l.Lines(); got != 50 {
		t.Errorf("Lines() = %d after 50 concurrent Logs, want 50", got)
	}
	if got := strings.Count(l.String(), "x\n"); got != 50 {
		t.Errorf("String() contains %d lines, want 50", got)
	}
}
