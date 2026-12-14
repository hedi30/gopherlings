package timeutil

import (
	"testing"
	"time"
)

func TestTimeout(t *testing.T) {
	for _, n := range []int{0, 1, 30, 3600} {
		if got, want := Timeout(n), time.Duration(n)*time.Second; got != want {
			t.Errorf("Timeout(%d) = %v, want %v", n, got, want)
		}
	}
}

func TestParseDate(t *testing.T) {
	got, err := ParseDate("2009-11-10")
	if err != nil {
		t.Fatalf("ParseDate(%q): unexpected error %v", "2009-11-10", err)
	}
	want := time.Date(2009, time.November, 10, 0, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Errorf("ParseDate(%q) = %v, want %v", "2009-11-10", got, want)
	}
	if _, err := ParseDate("10/11/2009"); err == nil {
		t.Errorf("ParseDate(%q): want an error, got nil", "10/11/2009")
	}
}

func TestDaysBetween(t *testing.T) {
	a := time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC)
	cases := []struct {
		b    time.Time
		want int
	}{
		{a, 0},
		{a.Add(36 * time.Hour), 1},
		{time.Date(2009, time.December, 25, 23, 0, 0, 0, time.UTC), 45},
	}
	for _, c := range cases {
		if got := DaysBetween(a, c.b); got != c.want {
			t.Errorf("DaysBetween(%v, %v) = %d, want %d", a, c.b, got, c.want)
		}
	}
}

func TestPretty(t *testing.T) {
	cases := []struct {
		t    time.Time
		want string
	}{
		{time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC), "Tue, 10 Nov 2009 23:00"},
		{time.Date(2024, time.February, 29, 9, 5, 0, 0, time.UTC), "Thu, 29 Feb 2024 09:05"},
	}
	for _, c := range cases {
		if got := Pretty(c.t); got != c.want {
			t.Errorf("Pretty(%v) = %q, want %q", c.t, got, c.want)
		}
	}
}
