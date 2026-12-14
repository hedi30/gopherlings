package reminder

import (
	"bytes"
	"testing"
	"time"
)

func TestNotify(t *testing.T) {
	// A fixed "now": the test means the same thing on every run, any day.
	now := time.Date(2030, time.March, 1, 9, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }

	tasks := []Task{
		{"write tests", now.Add(2 * time.Hour)},
		{"ship release", now.Add(30 * time.Hour)}, // too far away
		{"review PR", now.Add(-time.Hour)},        // overdue
		{"answer issue", now.Add(23*time.Hour + 30*time.Minute)},
	}

	var out bytes.Buffer
	n := NewNotifier(clock, &out)
	if got := n.Notify(tasks); got != 2 {
		t.Errorf("Notify returned %d, want 2", got)
	}
	want := "due soon: write tests (in 2h0m0s)\n" +
		"due soon: answer issue (in 23h30m0s)\n"
	if out.String() != want {
		t.Errorf("Notify wrote:\n%s\nwant:\n%s", out.String(), want)
	}
}

func TestNotifyLaterClock(t *testing.T) {
	// Move the clock: the same task becomes due.
	due := time.Date(2030, time.March, 3, 12, 0, 0, 0, time.UTC)
	tasks := []Task{{"renew domain", due}}

	var out bytes.Buffer
	early := NewNotifier(func() time.Time { return due.Add(-48 * time.Hour) }, &out)
	if got := early.Notify(tasks); got != 0 || out.Len() != 0 {
		t.Errorf("two days early: Notify = %d and wrote %q, want 0 and nothing", got, out.String())
	}
	late := NewNotifier(func() time.Time { return due.Add(-time.Minute) }, &out)
	if got := late.Notify(tasks); got != 1 || out.String() != "due soon: renew domain (in 1m0s)\n" {
		t.Errorf("one minute before: Notify = %d and wrote %q", got, out.String())
	}
}
