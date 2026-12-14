package config

// Parse parses a whole config file. It stops at the first error, which is
// always a *ParseError. Lines may end in "\n" or "\r\n".
func Parse(src string) (*Config, error) {
	// TODO: split into lines (strip a trailing \r), make a cursor per line, then:
	// skip blank/comment lines, handle [sections], or parse key = value.
	panic("TODO")
}

// parseSection parses a "[name]" header; c is at the '['. Errors:
//
//	[        -> "expected section name" (after the '[', spaces skipped)
//	[a b]    -> "expected ']'"          (at the b)
//	[a] x    -> "unexpected text after section header" (at the x)
func parseSection(c *cursor) (string, error) {
	c.pos++ // '['
	c.skipSpace()
	name := c.name()
	if name == "" {
		return "", c.errf("expected section name")
	}
	c.skipSpace()
	if c.peek() != ']' {
		return "", c.errf("expected ']'")
	}
	c.pos++
	if !c.done() {
		return "", c.errf("unexpected text after section header")
	}
	return name, nil
}
