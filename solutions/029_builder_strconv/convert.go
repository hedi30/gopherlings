// Building a string with += in a loop copies the whole string every time,
// because strings are immutable. For bigger jobs use strings.Builder, which
// grows an internal buffer the way append grows a slice:
//
//	var b strings.Builder     // the zero value is ready to use
//	b.WriteString("total")
//	b.WriteByte('=')
//	fmt.Fprintf(&b, "%d", 42) // a Builder is an io.Writer, so Fprintf works
//	s := b.String()           // "total=42"
//
// Converting between numbers and text is the job of package strconv:
//
//	strconv.Itoa(42)              // "42"
//	n, err := strconv.Atoi("42")  // 42, nil
//	n, err := strconv.Atoi("4x")  // 0, error: invalid syntax
//	strconv.ParseFloat, strconv.ParseBool, strconv.FormatInt(n, 2), strconv.Quote...
//
// GOTCHA: string(65) is NOT "65". It is "A", the character with code point
// 65! Converting an int to a string makes a one-rune string. It is such a
// common mistake that go vet reports string(int) conversions.
//
// And never throw away the error from Atoi: `n, _ := strconv.Atoi(s)`
// silently turns bad input into 0. Return the error to your caller instead.
//
// Make the package pass go vet and the tests.

package convert

import (
	"strconv"
	"strings"
)

// SumList parses a comma-separated list of integers such as "1,2, 3" and
// returns their sum. Spaces around the numbers are allowed. If any element
// is not a valid integer (including an empty one), SumList returns 0 and
// the error from strconv.
func SumList(s string) (int, error) {
	sum := 0
	for _, part := range strings.Split(s, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return 0, err
		}
		sum += n
	}
	return sum, nil
}

// Equation renders nums as a sum, like "1+2+3=6". With no numbers it
// returns "=0".
func Equation(nums ...int) string {
	var b strings.Builder
	sum := 0
	for i, n := range nums {
		if i > 0 {
			b.WriteByte('+')
		}
		b.WriteString(strconv.Itoa(n))
		sum += n
	}
	b.WriteByte('=')
	b.WriteString(strconv.Itoa(sum))
	return b.String()
}
