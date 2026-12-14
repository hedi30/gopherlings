// Early return is great when one failure makes the rest pointless. But
// when you VALIDATE a form, the user wants to see every problem at once,
// not fix one, resubmit, and discover the next.
//
// errors.Join (Go 1.20+) combines several errors into one:
//
//	err := errors.Join(errA, errB)
//	err.Error()             // "a's message\nb's message"
//	errors.Is(err, errA)    // true
//	errors.Is(err, errB)    // true, Is and As search every branch
//
// Nil arguments are skipped, and Join of nothing (or only nils) returns
// nil. That gives you a neat pattern:
//
//	var errs []error
//	if bad1 { errs = append(errs, Err1) }
//	if bad2 { errs = append(errs, Err2) }
//	return errors.Join(errs...)   // nil if errs is empty
//
// (You can also wrap several errors with fmt.Errorf("...%w...%w", a, b).)
//
// Validate gives up at the first problem. Make it report all of them, in
// the order Name, Email, Age.

package signup

import (
	"errors"
	"strings"
)

// Validation errors.
var (
	ErrNoName   = errors.New("name is required")
	ErrBadEmail = errors.New("email must contain @")
	ErrTooYoung = errors.New("must be at least 13")
)

// Form is a signup form.
type Form struct {
	Name  string
	Email string
	Age   int
}

// Validate returns every problem with f, joined, or nil if f is valid.
func Validate(f Form) error {
	var errs []error
	if f.Name == "" {
		errs = append(errs, ErrNoName)
	}
	if !strings.Contains(f.Email, "@") {
		errs = append(errs, ErrBadEmail)
	}
	if f.Age < 13 {
		errs = append(errs, ErrTooYoung)
	}
	return errors.Join(errs...)
}
