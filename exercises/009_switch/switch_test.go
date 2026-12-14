package switches

import "testing"

func TestDayKind(t *testing.T) {
	want := map[string]string{
		"mon": "weekday", "tue": "weekday", "wed": "weekday",
		"thu": "weekday", "fri": "weekday",
		"sat": "weekend", "sun": "weekend",
		"funday": "unknown", "": "unknown",
	}
	for day, w := range want {
		if got := DayKind(day); got != w {
			t.Errorf("DayKind(%q) = %q, want %q", day, got, w)
		}
	}
}

func TestGrade(t *testing.T) {
	tests := []struct {
		score int
		want  string
	}{
		{100, "A"}, {95, "A"}, {90, "A"},
		{89, "B"}, {80, "B"},
		{79, "C"}, {70, "C"},
		{69, "F"}, {0, "F"},
		{-1, "invalid"}, {101, "invalid"}, {1000, "invalid"},
	}
	for _, tt := range tests {
		if got := Grade(tt.score); got != tt.want {
			t.Errorf("Grade(%d) = %q, want %q", tt.score, got, tt.want)
		}
	}
}
