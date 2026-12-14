package config

// parseValue parses the value after '='. Leading spaces are skipped. On
// success c is just past the value. The value's Line is set to c.line.
//
//   - '"' starts a string (parseString)
//   - '[' starts a list (parseList)
//   - anything else is a bare word that runs until a space, tab, ',', ']',
//     '#' or the end of the line, and must be true, false or an integer
//     that fits in an int64 (strconv.ParseInt). Otherwise the error is
//     `invalid value "<word>"` at the start of the word.
//   - nothing at all (end of line or comment): "expected value"
func parseValue(c *cursor) (Value, error) {
	// TODO
	panic("TODO")
}

// parseString parses a double-quoted string; c is at the opening quote.
// Escapes: \" \\ \n \t. Errors:
//
//   - `unknown escape \q` at the backslash
//   - "unterminated string" at the opening quote, if the line ends first
func parseString(c *cursor) (string, error) {
	// TODO: use a strings.Builder; remember where the opening quote was.
	panic("TODO")
}

// parseList parses "[v, v, ...]" on one line; c is at the '['. Spaces are
// allowed everywhere, a trailing comma is allowed, and [] is an empty list
// (List is then empty but non-nil). Errors:
//
//   - "nested lists are not supported" at an inner '['
//   - "list elements must all have the same type" at the offending element
//   - "expected ',' or ']'" where something else follows an element
//     (including the end of the line)
func parseList(c *cursor) (Value, error) {
	// TODO
	panic("TODO")
}
