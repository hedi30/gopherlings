// Package time has two main types: time.Time (an instant) and
// time.Duration (an int64 count of NANOSECONDS).
//
//	d := 90 * time.Second              // untyped constant * Duration: fine
//	d.Minutes()                        // 1.5
//	later := t.Add(2 * time.Hour)
//	elapsed := end.Sub(start)          // Time - Time = Duration
//
// Go has no implicit numeric conversions, so `n * time.Second` with n an int
// does not compile - convert first. And time.Duration(30) is 30 NANOseconds.
//
// Formatting is... unique. Instead of %Y-%m-%d, you write the REFERENCE TIME
// the way you want yours to look:
//
//	Mon Jan 2 15:04:05 MST 2006        (1 2 3 4 5 6 7: month day hour min sec year zone)
//
//	t.Format("2006-01-02")             // "2009-11-10"
//	t.Format("Jan 2, 2006 at 3:04pm")  // "Nov 10, 2009 at 11:00pm"
//	time.Parse("2006-01-02", "2024-02-29")
//
// "15" is the 24-hour clock, "03" or "3" the 12-hour one. Use the
// predefined layouts (time.RFC3339, time.DateOnly, ...) when they fit.
//
// Fix the four helpers below.

package timeutil

import "time"

// Timeout converts a number of seconds from a config file to a Duration.
func Timeout(seconds int) time.Duration {
	return time.Duration(seconds) * time.Second
}

// ParseDate parses a date like "2009-11-10".
func ParseDate(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}

// DaysBetween returns the number of whole days from a to b.
func DaysBetween(a, b time.Time) int {
	return int(b.Sub(a).Hours() / 24)
}

// Pretty formats t like "Tue, 10 Nov 2009 23:00" (24-hour clock).
func Pretty(t time.Time) string {
	return t.Format("Mon, 02 Jan 2006 15:04")
}
