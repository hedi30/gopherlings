package jobqueue

import "time"

// Backoff returns how long to wait after the given failed attempt
// (1-based) before trying again: exponential backoff that doubles each
// time, starting at base and capped at maxDelay (maxDelay <= 0: no cap).
//
//	base=1s, max=10s:  attempt 1 -> 1s, 2 -> 2s, 3 -> 4s, 4 -> 8s, 5 -> 10s, 6 -> 10s ...
//
// It must never overflow, even for attempt 1000: a time.Duration is an
// int64 of nanoseconds, and 1s * 2^40 already wraps around to garbage.
// Attempts below 1 are treated as 1; base <= 0 gives 0.
func Backoff(attempt int, base, maxDelay time.Duration) time.Duration {
	if base <= 0 {
		return 0
	}
	d := base
	for range max(1, attempt) - 1 {
		if maxDelay > 0 && d >= maxDelay {
			break
		}
		if d > (1<<63-1)/2 { // doubling would overflow
			break
		}
		d *= 2
	}
	if maxDelay > 0 && d > maxDelay {
		d = maxDelay
	}
	return d
}
