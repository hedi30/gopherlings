// Sentinels carry no data. When callers need DETAILS (which field? which
// line? what HTTP status?), define your own error TYPE. Any type with an
// `Error() string` method is an error:
//
//	type FieldError struct{ Field, Msg string }
//	func (e *FieldError) Error() string { ... }
//
// (Like a Rust error struct with a Display impl. Here the method is all
// you need.)
//
// To get the struct back out of a wrapped chain, use errors.As. It walks
// the chain like errors.Is, but it looks for a TYPE and fills in your
// variable:
//
//	var fe *FieldError
//	if errors.As(err, &fe) {   // note the &: As needs a pointer to your variable
//		fmt.Println(fe.Field)
//	}
//
// Since Go 1.26 there is also a generic shortcut that reads nicer:
//
//	if fe, ok := errors.AsType[*FieldError](err); ok { ... }
//
// A plain type assertion err.(*FieldError) only looks at the outermost
// error, so it fails as soon as somebody wraps it.
//
// Give *FieldError its Error method, then fix BadField.

package form

import (
	"errors"
	"fmt"
	"strconv"
)

// FieldError reports a problem with one form field.
type FieldError struct {
	Field string
	Msg   string
}

// Error formats the error as "<field>: <msg>".
func (e *FieldError) Error() string {
	return e.Field + ": " + e.Msg
}

// ParseAge parses the "age" form field.
func ParseAge(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse age: %w", &FieldError{Field: "age", Msg: "not a number"})
	}
	if n < 0 {
		return 0, fmt.Errorf("parse age: %w", &FieldError{Field: "age", Msg: "negative"})
	}
	return n, nil
}

// BadField reports which field is invalid, if err has a *FieldError
// anywhere in its chain.
func BadField(err error) (string, bool) {
	var fe *FieldError
	if errors.As(err, &fe) {
		return fe.Field, true
	}
	return "", false
}
