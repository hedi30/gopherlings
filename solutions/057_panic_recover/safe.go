// Go does have panics, like Rust's panic!. A panic unwinds the stack,
// running deferred calls on the way, and crashes the program unless
// something RECOVERS it:
//
//	defer func() {
//		if r := recover(); r != nil {
//			// r is the value passed to panic (or a runtime error)
//		}
//	}()
//
// recover only does something when it is called DIRECTLY inside a
// deferred function, while a panic is unwinding. Anywhere else it just
// returns nil. To turn a panic into an error, assign to a NAMED result
// from the deferred function. Deferred functions can change the return
// values.
//
// WHEN TO PANIC: almost never. Panics are for programmer bugs (index out
// of range, nil dereference, "impossible" states), not for bad input,
// missing files or network trouble. Those are errors. Library code
// should not let panics escape to its callers.
//
// One accepted idiom: Must-functions, like regexp.MustCompile or
// template.Must. They panic on error and are meant for values that are
// known at init time, where a failure means a bug in the program:
//
//	var re = regexp.MustCompile(`^\d+$`)
//
// (Servers like net/http recover panics per request, so one bad handler
// doesn't kill the whole process.)
//
// Fix SafeDiv's recovery, and make MustAtoi live up to its name.

package safe

import (
	"fmt"
	"strconv"
)

// SafeDiv returns a / b. If the division panics (b == 0), it returns an
// error instead of crashing.
func SafeDiv(a, b int) (q int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("safe: recovered: %v", r)
		}
	}()
	return a / b, nil
}

// MustAtoi is like strconv.Atoi but panics if s is not a number. Use it
// only for constants that are known to be valid.
func MustAtoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}
