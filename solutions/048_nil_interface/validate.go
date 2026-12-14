// THE most famous Go gotcha. Take a deep breath.
//
// An interface value is a PAIR: (concrete type, value). It is nil only if
// BOTH halves are nil:
//
//	var err error            // (nil, nil)          -> err == nil is true
//	var p *MyErr = nil
//	err = p                  // (*MyErr, nil)       -> err == nil is FALSE!
//
// The second interface holds a type, so it is not nil, even though the
// pointer inside it is. The caller's `if err != nil` fires and they get an
// "error" that is really nothing.
//
// The pattern that causes it: a function keeps a typed pointer variable
// and returns it through an `error` (or other interface) result. The fix
// is simple: when there is no error, return a literal nil, never a nil
// *T stored in an interface. Better still, don't keep typed error
// variables around. Return the error where it happens.
//
// (Rust can't have this bug: Option<Box<dyn Error>> is either None or
// Some.)
//
// Validate reports errors for invalid input... and also for valid input.

package validate

// FieldError says which field is invalid.
type FieldError struct {
	Field string
}

func (e *FieldError) Error() string { return "invalid " + e.Field }

// Validate checks a user's name and age. It returns nil when both are fine.
func Validate(name string, age int) error {
	var ferr *FieldError
	if name == "" {
		ferr = &FieldError{Field: "name"}
	} else if age < 0 || age > 150 {
		ferr = &FieldError{Field: "age"}
	}
	if ferr != nil {
		return ferr
	}
	return nil
}
