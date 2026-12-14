package server

import (
	"io"
	"log/slog"
	"testing"
	"time"
)

func TestDefaults(t *testing.T) {
	s := New(":8080")
	if s.Addr() != ":8080" {
		t.Errorf("Addr() = %q, want %q", s.Addr(), ":8080")
	}
	if s.Timeout() != 30*time.Second {
		t.Errorf("default Timeout() = %v, want 30s", s.Timeout())
	}
	if s.MaxConns() != 100 {
		t.Errorf("default MaxConns() = %d, want 100", s.MaxConns())
	}
	if s.Logger() != slog.Default() {
		t.Errorf("default Logger() is not slog.Default()")
	}
}

func TestOptionsOverrideDefaults(t *testing.T) {
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	s := New(":9090", WithTimeout(5*time.Second), WithMaxConns(7), WithLogger(quiet))
	if s.Timeout() != 5*time.Second {
		t.Errorf("WithTimeout(5s): Timeout() = %v, want 5s", s.Timeout())
	}
	if s.MaxConns() != 7 {
		t.Errorf("WithMaxConns(7): MaxConns() = %d, want 7", s.MaxConns())
	}
	if s.Logger() != quiet {
		t.Errorf("WithLogger: Logger() did not return the logger passed in")
	}
}

func TestLaterOptionsWin(t *testing.T) {
	s := New(":1", WithMaxConns(1), WithMaxConns(2))
	if s.MaxConns() != 2 {
		t.Errorf("WithMaxConns(1), WithMaxConns(2): MaxConns() = %d, want 2", s.MaxConns())
	}
	// Options are plain values: they can be collected and reused.
	prod := []Option{WithTimeout(time.Minute), WithMaxConns(1000)}
	if s := New(":2", prod...); s.Timeout() != time.Minute || s.MaxConns() != 1000 {
		t.Errorf("New(prod...) = timeout %v, maxConns %d; want 1m0s, 1000", s.Timeout(), s.MaxConns())
	}
}
