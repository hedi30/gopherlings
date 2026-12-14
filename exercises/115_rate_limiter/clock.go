package ratelimit

import "time"

// Clock is the limiter's view of time. Production code uses SystemClock;
// tests inject a fake clock they can move forward by hand, so they never
// have to sleep. Injecting time like this is one of the most useful testing
// tricks in Go - you will see it in every serious codebase.
type Clock interface {
	Now() time.Time
	After(d time.Duration) <-chan time.Time
}

// SystemClock is the real wall clock.
var SystemClock Clock = systemClock{}

type systemClock struct{}

func (systemClock) Now() time.Time                         { return time.Now() }
func (systemClock) After(d time.Duration) <-chan time.Time { return time.After(d) }
