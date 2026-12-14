// Go's switch is friendlier than C's:
//   - no break needed: a case does NOT fall through into the next one
//   - one case can list several values:   case "a", "e", "i":
//   - cases can be any expression, not just constants
//   - a switch with no tag is a neat replacement for if / else-if chains:
//
//	switch {
//	case n < 0:
//		return "negative"
//	case n == 0:
//		return "zero"
//	default:
//		return "positive"
//	}
//
// Cases are tried top to bottom, and the first match wins.
//
// The flip side, which trips up C programmers: an EMPTY case is not a
// fall-through. It matches, does nothing, and the switch is over!
//
//	switch c {
//	case 'x':        // c == 'x' runs... nothing
//	case 'y':
//		return true
//	}
//
// (A `fallthrough` keyword exists, but you will rarely see it in real code.)
//
// Fix DayKind and Grade so the tests in switch_test.go pass.

package switches

// DayKind returns "weekday" for "mon".."fri", "weekend" for "sat" and
// "sun", and "unknown" for anything else.
func DayKind(day string) string {
	switch day {
	case "mon":
	case "tue":
	case "wed":
	case "thu":
	case "fri":
		return "weekday"
	case "sat":
	case "sun":
		return "weekend"
	}
	return "unknown"
}

// Grade turns a score into a letter: 90 and up "A", 80 and up "B",
// 70 and up "C", anything lower "F". Scores outside 0..100 are "invalid".
func Grade(score int) string {
	switch {
	// TODO: scores outside 0..100 should be "invalid"
	case score >= 70:
		return "C"
	case score >= 80:
		return "B"
	case score >= 90:
		return "A"
	default:
		return "F"
	}
}
