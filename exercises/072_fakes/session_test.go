package session

import (
	"testing"
	"time"
)

// fakeClock is a Clock whose time only moves when the test says so.
type fakeClock struct {
	now time.Time
}

// TODO: give fakeClock a Now method (so it satisfies Clock) and an
// Advance(d time.Duration) method that moves its time forward by d.

var _ Clock = (*fakeClock)(nil) // compile-time check

func TestSessionExpires(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	s := NewStoreWithClock(30*time.Minute, clock)
	s.Create("abc")

	if !s.Valid("abc") {
		t.Fatal("new session is not valid")
	}
	clock.Advance(29 * time.Minute)
	if !s.Valid("abc") {
		t.Error("session expired after 29m, want valid until 30m")
	}
	clock.Advance(time.Minute)
	if s.Valid("abc") {
		t.Error("session still valid after 30m, want expired")
	}
}

func TestSessionsAreIndependent(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	s := NewStoreWithClock(time.Hour, clock)
	s.Create("early")
	clock.Advance(45 * time.Minute)
	s.Create("late")
	clock.Advance(30 * time.Minute)
	if s.Valid("early") {
		t.Error(`"early" is valid 75m after creation, want expired`)
	}
	if !s.Valid("late") {
		t.Error(`"late" expired 30m after creation, want valid`)
	}
	if s.Valid("never-created") {
		t.Error("unknown token is valid")
	}
}

func TestSystemClock(t *testing.T) {
	s := NewStore(time.Hour)
	s.Create("x")
	if !s.Valid("x") {
		t.Error("with the real clock, a brand-new session is not valid")
	}
}
