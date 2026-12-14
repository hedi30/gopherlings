// Once errors are wrapped, == stops working:
//
//	err := fmt.Errorf("load: %w", ErrNotFound)
//	err == ErrNotFound          // false: err is a new wrapper value
//	errors.Is(err, ErrNotFound) // true: Is follows the %w chain
//
// errors.Is unwraps layer after layer and compares each one with the
// target. ALWAYS use errors.Is for sentinel errors, even where == would
// work today, because somebody may add a wrap tomorrow. (Linters like
// errorlint flag `err == ErrX`.)
//
// The chain is only as strong as its weakest link: a single layer that
// uses %v instead of %w turns the error into plain text, and errors.Is
// can't see through it.
//
// This is a typical layered app: findUser (data layer) wraps
// ErrNotFound, LoadProfile (service layer) wraps again, and StatusCode
// (HTTP layer) turns errors into status codes. Find the broken link and
// the broken comparisons.

package app

import (
	"errors"
	"fmt"
)

// Sentinel errors.
var (
	ErrNotFound  = errors.New("not found")
	ErrForbidden = errors.New("forbidden")
)

var users = map[int]string{1: "ada", 2: "root"}

func findUser(id int) (string, error) {
	name, ok := users[id]
	if !ok {
		return "", fmt.Errorf("user %d: %w", id, ErrNotFound)
	}
	return name, nil
}

// LoadProfile returns the profile of user id, as seen by user viewer.
// Only root may see root's profile.
func LoadProfile(id, viewer int) (string, error) {
	if id == 2 && viewer != 2 {
		return "", fmt.Errorf("load profile %d: %w", id, ErrForbidden)
	}
	name, err := findUser(id)
	if err != nil {
		return "", fmt.Errorf("load profile: %w", err)
	}
	return "profile of " + name, nil
}

// StatusCode maps an error to an HTTP status code:
// nil -> 200, ErrNotFound -> 404, ErrForbidden -> 403, anything else -> 500.
func StatusCode(err error) int {
	switch {
	case err == nil:
		return 200
	case errors.Is(err, ErrNotFound):
		return 404
	case errors.Is(err, ErrForbidden):
		return 403
	default:
		return 500
	}
}
