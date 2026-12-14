package calc

import "fmt"

// Error is a lexing, parsing or evaluation error at a byte offset in the
// source. Use errors.As to get at the position.
type Error struct {
	Pos int
	Msg string
}

func (e *Error) Error() string { return fmt.Sprintf("%d: %s", e.Pos, e.Msg) }
