package quiz1

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestToFahrenheit(t *testing.T) {
	tests := []struct{ c, f float64 }{
		{0, 32}, {100, 212}, {-40, -40}, {37, 98.6},
	}
	for _, tt := range tests {
		if got := ToFahrenheit(tt.c); !near(got, tt.f) {
			t.Errorf("ToFahrenheit(%v) = %v, want %v", tt.c, got, tt.f)
		}
	}
}

func TestClassify(t *testing.T) {
	tests := []struct {
		c    float64
		want string
	}{
		{-10, "freezing"}, {-0.5, "freezing"},
		{0, "cold"}, {14.9, "cold"},
		{15, "mild"}, {24.9, "mild"},
		{25, "hot"}, {40, "hot"},
	}
	for _, tt := range tests {
		if got := Classify(tt.c); got != tt.want {
			t.Errorf("Classify(%v) = %q, want %q", tt.c, got, tt.want)
		}
	}
}

func TestStats(t *testing.T) {
	tests := []struct {
		in           []float64
		lo, hi, mean float64
	}{
		{[]float64{3, -2, 10}, -2, 10, 11.0 / 3},
		{[]float64{5, 7}, 5, 7, 6},
		{[]float64{-3, -1}, -3, -1, -2},
		{[]float64{4}, 4, 4, 4},
	}
	for _, tt := range tests {
		lo, hi, mean, ok := Stats(tt.in...)
		if !ok || !near(lo, tt.lo) || !near(hi, tt.hi) || !near(mean, tt.mean) {
			t.Errorf("Stats(%v) = %v, %v, %v, %t; want %v, %v, %v, true",
				tt.in, lo, hi, mean, ok, tt.lo, tt.hi, tt.mean)
		}
	}
	if lo, hi, mean, ok := Stats(); ok || lo != 0 || hi != 0 || mean != 0 {
		t.Errorf("Stats() = %v, %v, %v, %t; want 0, 0, 0, false", lo, hi, mean, ok)
	}
}

func TestReport(t *testing.T) {
	want := "3 readings: min 1.5, max 20.0, mean 10.2 (cold)"
	if got := Report(1.5, 20, 9); got != want {
		t.Errorf("Report(1.5, 20, 9) =\n  %q\nwant\n  %q", got, want)
	}
	want = "2 readings: min 24.0, max 30.0, mean 27.0 (hot)"
	if got := Report(30, 24); got != want {
		t.Errorf("Report(30, 24) =\n  %q\nwant\n  %q", got, want)
	}
	if got := Report(); got != "no readings" {
		t.Errorf("Report() = %q, want %q", got, "no readings")
	}
}
