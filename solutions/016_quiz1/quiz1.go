// Quiz 1!
//
// This little weather-statistics package uses most of chapter 1:
// constants, conversions, switch, loops, multiple and named results,
// variadic functions and Sprintf.
//
// It contains FIVE bugs. Some stop it from compiling, some only show up
// in the tests. quiz1_test.go is the spec - read it.
//
// One extra gotcha to watch for: constant arithmetic between untyped
// INTEGER constants is integer arithmetic, even if the result ends up in a
// float expression. 7/2 is 3, and 7.0/2 is 3.5.

package quiz1

import "fmt"

// Temperature thresholds in degrees Celsius.
const (
	Freezing = 0
	Mild     = 15
	Hot      = 25
)

// ToFahrenheit converts Celsius to Fahrenheit: F = C * 9/5 + 32.
func ToFahrenheit(c float64) float64 {
	return c*9/5 + 32
}

// Classify describes a temperature: below Freezing is "freezing", below
// Mild is "cold", below Hot is "mild", anything else is "hot".
func Classify(c float64) string {
	switch {
	case c < Freezing:
		return "freezing"
	case c < Mild:
		return "cold"
	case c < Hot:
		return "mild"
	default:
		return "hot"
	}
}

// Stats returns the lowest, the highest and the mean reading.
// ok is false (and everything else zero) when there are no readings.
func Stats(readings ...float64) (lo, hi, mean float64, ok bool) {
	if len(readings) == 0 {
		return
	}
	lo, hi = readings[0], readings[0]
	sum := 0.0
	for _, r := range readings {
		if r < lo {
			lo = r
		}
		if r > hi {
			hi = r
		}
		sum += r
	}
	mean = sum / float64(len(readings))
	return lo, hi, mean, true
}

// Report returns a one-line summary such as
// "3 readings: min 1.5, max 20.0, mean 10.2 (cold)", or "no readings".
func Report(readings ...float64) string {
	lo, hi, mean, ok := Stats(readings...)
	if !ok {
		return "no readings"
	}
	return fmt.Sprintf("%d readings: min %.1f, max %.1f, mean %.1f (%s)",
		len(readings), lo, hi, mean, Classify(mean))
}
