// An interface value hides the concrete type it holds. A TYPE ASSERTION
// gets it back:
//
//	var v any = "hello"   // any is an alias for interface{}: every type satisfies it
//	s := v.(string)       // s == "hello"
//	n := v.(int)          // PANIC: interface holds string, not int
//
// The panicking form is rarely what you want. Use the "comma ok" form,
// which never panics:
//
//	n, ok := v.(int)      // n == 0, ok == false
//
// You can assert to an INTERFACE too, which asks "does the value inside
// also have these methods?". Real code does this all the time to use an
// optional capability:
//
//	if c, ok := w.(io.Closer); ok { c.Close() }
//
// (In Rust this is roughly `Any::downcast_ref`, but in Go you will meet
// it much more often.)
//
// Fix AsString so it never panics, and write CloseIfCloser.

package assert

import "io"

// AsString returns the string inside v and true, or "" and false if v
// does not hold a string.
func AsString(v any) (string, bool) {
	return v.(string), true
}

// CloseIfCloser calls Close if v has a `Close() error` method (that is, if
// it satisfies io.Closer). It reports whether Close was called, and the
// error Close returned.
func CloseIfCloser(v any) (bool, error) {
	// TODO
	var _ io.Closer // (delete this line once you use io.Closer for real)
	return false, nil
}
