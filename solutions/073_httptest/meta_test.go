package greet

// This file tests your tests. Don't edit it.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"testing"
)

// broken is the real handler with one bug switched on.
type broken struct {
	contentType string // "" means application/json
	greeting    string // "" means "Hello, %s!"
	allowEmpty  bool   // answer 200 even without a name
	allowPost   bool   // treat POST like GET
	noAllow     bool   // forget the Allow header on 405
}

func (b broken) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && !(b.allowPost && r.Method == http.MethodPost) {
		if !b.noAllow {
			w.Header().Set("Allow", http.MethodGet)
		}
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	name := r.URL.Query().Get("name")
	if name == "" && !b.allowEmpty {
		http.Error(w, "missing name", http.StatusBadRequest)
		return
	}
	ct, format := b.contentType, b.greeting
	if ct == "" {
		ct = "application/json"
	}
	if format == "" {
		format = "Hello, %s!"
	}
	w.Header().Set("Content-Type", ct)
	json.NewEncoder(w).Encode(response{Greeting: fmt.Sprintf(format, name)})
}

// spy is a fake testing.TB that records whether a failure was reported.
type spy struct {
	testing.TB
	failed bool
}

func (s *spy) Helper()             {}
func (s *spy) Log(...any)          {}
func (s *spy) Logf(string, ...any) {}
func (s *spy) Error(...any)        { s.failed = true }
func (s *spy) Errorf(string, ...any) {
	s.failed = true
}
func (s *spy) Fail()        { s.failed = true }
func (s *spy) Failed() bool { return s.failed }
func (s *spy) Fatal(...any) { s.FailNow() }
func (s *spy) Fatalf(string, ...any) {
	s.FailNow()
}
func (s *spy) FailNow() { s.failed = true; runtime.Goexit() }

func TestChecksCatchBrokenHandlers(t *testing.T) {
	cases := []struct {
		bug string
		h   broken
	}{
		{"sends Content-Type text/plain", broken{contentType: "text/plain; charset=utf-8"}},
		{`greets with "Hi, Ada!"`, broken{greeting: "Hi, %s!"}},
		{"answers 200 when the name is missing", broken{allowEmpty: true}},
		{"accepts POST", broken{allowPost: true}},
		{"forgets the Allow header on 405", broken{noAllow: true}},
	}
	for _, c := range cases {
		s := &spy{TB: t}
		done := make(chan struct{})
		go func() {
			defer close(done)
			defer func() {
				if recover() != nil {
					s.failed = true // a panic counts as catching it
				}
			}()
			checkGreetHandler(s, c.h)
		}()
		<-done
		if !s.failed {
			t.Errorf("checkGreetHandler passes a handler that %s", c.bug)
		}
	}
}
