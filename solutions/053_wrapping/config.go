// A bare error that bubbles up through five layers ends up as a log line
// like:
//
//	strconv.Atoi: parsing "abc": invalid syntax
//
// Parsing WHAT? Where? Good Go code ADDS CONTEXT at each layer with
// fmt.Errorf:
//
//	return fmt.Errorf("reading %s: %w", path, err)
//
// The %w verb (w for "wrap") formats err like %v does, but it also
// remembers err inside the new error. Code further up can then still get
// at the original with errors.Unwrap, errors.Is or errors.As. With %v you
// get the same text, but the chain is cut and the original error is gone.
//
// This is what Rust's anyhow::Context / .context("...") does. In Go it is
// built in.
//
// Style: lowercase messages, no trailing period, no "error:" or "failed
// to" prefixes. The result reads like a path:
//
//	config: parsing PORT "abc": strconv.Atoi: parsing "abc": invalid syntax
//
// Make Port wrap the parse error with context, as the tests describe.

package config

import (
	"errors"
	"fmt"
	"strconv"
)

// Port reads the PORT setting from env.
func Port(env map[string]string) (int, error) {
	s, ok := env["PORT"]
	if !ok {
		return 0, errors.New("config: PORT not set")
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("config: parsing PORT %q: %w", s, err)
	}
	if n < 1 || n > 65535 {
		return 0, fmt.Errorf("config: PORT %d out of range 1-65535", n)
	}
	return n, nil
}
