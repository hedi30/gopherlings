package wallet

// This file tests your helpers. Don't edit it.
//
// spy is a fake testing.TB. Embedding the real TB fills in every method we
// don't override (testing.TB has an unexported method, so you can't
// implement it from scratch; embedding is the standard trick).

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"
)

type spy struct {
	testing.TB
	helper bool
	errs   []string
	fatal  bool
}

func (s *spy) Helper()                   { s.helper = true }
func (s *spy) Error(a ...any)            { s.errs = append(s.errs, fmt.Sprint(a...)) }
func (s *spy) Errorf(f string, a ...any) { s.errs = append(s.errs, fmt.Sprintf(f, a...)) }
func (s *spy) Fail()                     { s.errs = append(s.errs, "") }
func (s *spy) Fatal(a ...any)            { s.Error(a...); s.FailNow() }
func (s *spy) Fatalf(f string, a ...any) { s.Errorf(f, a...); s.FailNow() }
func (s *spy) FailNow()                  { s.fatal = true; runtime.Goexit() }
func (s *spy) Failed() bool              { return len(s.errs) > 0 || s.fatal }

// runSpy calls f with a spy, in its own goroutine so FailNow can stop it.
func runSpy(t *testing.T, f func(tb testing.TB)) *spy {
	s := &spy{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		f(s)
	}()
	<-done
	return s
}

func TestHelpersCallHelper(t *testing.T) {
	sentinel := errors.New("sentinel")
	calls := map[string]func(testing.TB){
		"assertEqual":   func(tb testing.TB) { assertEqual(tb, 1, 2) },
		"assertNoError": func(tb testing.TB) { assertNoError(tb, errors.New("boom")) },
		"assertErrorIs": func(tb testing.TB) { assertErrorIs(tb, nil, sentinel) },
	}
	for name, call := range calls {
		if s := runSpy(t, call); !s.helper {
			t.Errorf("%s does not call t.Helper(), so failures point at the helper, not the caller", name)
		}
	}
}

func TestAssertEqual(t *testing.T) {
	if s := runSpy(t, func(tb testing.TB) { assertEqual(tb, 5, 5) }); s.Failed() {
		t.Errorf("assertEqual(5, 5) reported a failure: %q", s.errs)
	}
	s := runSpy(t, func(tb testing.TB) { assertEqual(tb, "apple", "pear") })
	if !s.Failed() {
		t.Fatal(`assertEqual("apple", "pear") did not report a failure`)
	}
	if s.fatal {
		t.Error(`assertEqual("apple", "pear") stopped the test; use Errorf so later checks still run`)
	}
	msg := strings.Join(s.errs, " ")
	g, w, p := strings.Index(msg, "apple"), strings.Index(msg, "want"), strings.LastIndex(msg, "pear")
	if g < 0 || w < 0 || p < 0 || !(g < w && w < p) {
		t.Errorf(`assertEqual("apple", "pear") said %q; want a message like "got \"apple\", want \"pear\""`, msg)
	}
}

func TestAssertNoError(t *testing.T) {
	if s := runSpy(t, func(tb testing.TB) { assertNoError(tb, nil) }); s.Failed() {
		t.Errorf("assertNoError(nil) reported a failure: %q", s.errs)
	}
	s := runSpy(t, func(tb testing.TB) { assertNoError(tb, errors.New("disk on fire")) })
	if !s.fatal {
		t.Error("assertNoError(err) did not stop the test; use Fatalf, the rest of the test can't make sense")
	}
	if msg := strings.Join(s.errs, " "); !strings.Contains(msg, "disk on fire") {
		t.Errorf("assertNoError(err) said %q; the message should include the error itself", msg)
	}
}

func TestAssertErrorIs(t *testing.T) {
	target := errors.New("not found")
	wrapped := fmt.Errorf("loading user 7: %w", target)
	if s := runSpy(t, func(tb testing.TB) { assertErrorIs(tb, wrapped, target) }); s.Failed() {
		t.Errorf("assertErrorIs(wrapped target, target) reported a failure: %q", s.errs)
	}
	for _, err := range []error{nil, errors.New("timeout")} {
		s := runSpy(t, func(tb testing.TB) { assertErrorIs(tb, err, target) })
		if !s.Failed() {
			t.Errorf("assertErrorIs(%v, %v) did not report a failure", err, target)
			continue
		}
		if msg := strings.Join(s.errs, " "); !strings.Contains(msg, "not found") {
			t.Errorf("assertErrorIs(%v, %v) said %q; mention the error you wanted", err, target, msg)
		}
	}
}
