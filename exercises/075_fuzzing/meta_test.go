package reverse

// This file tests your tests. Don't edit it.

import (
	"runtime"
	"testing"
)

// byteReverse is the original, buggy Reverse.
func byteReverse(s string) string {
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}

type spy struct {
	testing.TB
	failed bool
}

func (s *spy) Helper()               {}
func (s *spy) Error(...any)          { s.failed = true }
func (s *spy) Errorf(string, ...any) { s.failed = true }
func (s *spy) Fail()                 { s.failed = true }
func (s *spy) Failed() bool          { return s.failed }
func (s *spy) Fatal(...any)          { s.FailNow() }
func (s *spy) Fatalf(string, ...any) { s.FailNow() }
func (s *spy) FailNow()              { s.failed = true; runtime.Goexit() }

func TestSeedsCatchByteReverse(t *testing.T) {
	for _, seed := range seeds {
		s := &spy{TB: t}
		done := make(chan struct{})
		go func() {
			defer close(done)
			checkReverse(s, byteReverse, seed)
		}()
		<-done
		if s.failed {
			return // this seed + your properties catch the bug
		}
	}
	t.Error("checkReverse passes the byte-reversing Reverse on every seed: " +
		"you need a non-ASCII seed AND a property that notices broken characters")
}
