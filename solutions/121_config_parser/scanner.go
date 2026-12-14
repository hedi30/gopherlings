package config

import "fmt"

// ParseError is a syntax error at a position in the input.
// Line and Col are 1-based; Col counts bytes.
type ParseError struct {
	Line int
	Col  int
	Msg  string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("%d:%d: %s", e.Line, e.Col, e.Msg)
}

// cursor walks over one line of input.
type cursor struct {
	text string // the line, without the newline
	line int    // 1-based line number
	pos  int    // 0-based byte offset into text
}

// errAt returns a *ParseError at byte offset pos of this line.
func (c *cursor) errAt(pos int, format string, args ...any) error {
	return &ParseError{Line: c.line, Col: pos + 1, Msg: fmt.Sprintf(format, args...)}
}

// errf returns a *ParseError at the current position.
func (c *cursor) errf(format string, args ...any) error {
	return c.errAt(c.pos, format, args...)
}

// skipSpace skips spaces and tabs.
func (c *cursor) skipSpace() {
	for c.pos < len(c.text) && (c.text[c.pos] == ' ' || c.text[c.pos] == '\t') {
		c.pos++
	}
}

// done reports whether only spaces and/or a comment remain on the line.
// It skips the spaces.
func (c *cursor) done() bool {
	c.skipSpace()
	return c.pos >= len(c.text) || c.text[c.pos] == '#'
}

// peek returns the current byte, or 0 at the end of the line.
func (c *cursor) peek() byte {
	if c.pos >= len(c.text) {
		return 0
	}
	return c.text[c.pos]
}

func isNameStart(b byte) bool {
	return b == '_' || 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z'
}

func isNameChar(b byte) bool {
	return isNameStart(b) || b == '-' || '0' <= b && b <= '9'
}

// name reads a key or section name: a letter or '_' followed by letters,
// digits, '_' and '-'. It returns "" (and does not move) if there is none.
func (c *cursor) name() string {
	if !isNameStart(c.peek()) {
		return ""
	}
	start := c.pos
	for c.pos < len(c.text) && isNameChar(c.text[c.pos]) {
		c.pos++
	}
	return c.text[start:c.pos]
}
