// Go has no exceptions. A function that can fail returns an `error` as
// its LAST result, and the caller checks it right away:
//
//	n, err := strconv.Atoi("42")
//	if err != nil {
//		return 0, err // pass it up (Rust's `?`, written out by hand)
//	}
//	// from here on, n is good to use
//
// `error` is just an interface with one method, Error() string. A nil
// error means success. It's the same idea as Rust's Result<T, E>, except
// that you get both values back and checking is up to you. So check!
//
// The house style is the EARLY RETURN: handle the error and get out, and
// keep the happy path unindented down the left edge. Avoid `else` after
// a return.
//
// Swallowing errors with `n, _ := ...` compiles fine, and it is how bugs
// slip in quietly: on failure, n is just 0.
//
// Fix parseAge: check the error from strconv.Atoi before anything else.

package main

import (
	"errors"
	"fmt"
	"strconv"
)

// parseAge converts s to an age. Ages cannot be negative.
func parseAge(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	if n < 0 {
		return 0, errors.New("age cannot be negative")
	}
	return n, nil
}

func main() {
	for _, in := range []string{"42", "-3", "abc"} {
		age, err := parseAge(in)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Println("age:", age)
	}
}
