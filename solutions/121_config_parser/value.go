package config

import (
	"strconv"
	"strings"
)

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
	c.skipSpace()
	switch c.peek() {
	case 0, '#':
		return Value{}, c.errf("expected value")
	case '"':
		s, err := parseString(c)
		return Value{Kind: String, Str: s, Line: c.line}, err
	case '[':
		return parseList(c)
	}

	start := c.pos
	for c.pos < len(c.text) && !strings.ContainsRune(" \t,]#", rune(c.text[c.pos])) {
		c.pos++
	}
	word := c.text[start:c.pos]
	switch word {
	case "":
		return Value{}, c.errf("expected value")
	case "true", "false":
		return Value{Kind: Bool, Bool: word == "true", Line: c.line}, nil
	}
	n, err := strconv.ParseInt(word, 10, 64)
	if err != nil {
		return Value{}, c.errAt(start, "invalid value %q", word)
	}
	return Value{Kind: Int, Int: n, Line: c.line}, nil
}

// parseString parses a double-quoted string; c is at the opening quote.
// Escapes: \" \\ \n \t. Errors:
//
//   - `unknown escape \q` at the backslash
//   - "unterminated string" at the opening quote, if the line ends first
func parseString(c *cursor) (string, error) {
	open := c.pos
	c.pos++
	var b strings.Builder
	for c.pos < len(c.text) {
		ch := c.text[c.pos]
		switch ch {
		case '"':
			c.pos++
			return b.String(), nil
		case '\\':
			if c.pos+1 >= len(c.text) {
				return "", c.errAt(open, "unterminated string")
			}
			switch esc := c.text[c.pos+1]; esc {
			case '"', '\\':
				b.WriteByte(esc)
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			default:
				return "", c.errf("unknown escape \\%c", esc)
			}
			c.pos += 2
		default:
			b.WriteByte(ch)
			c.pos++
		}
	}
	return "", c.errAt(open, "unterminated string")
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
	c.pos++ // '['
	list := Value{Kind: List, List: []Value{}, Line: c.line}
	for {
		c.skipSpace()
		if c.peek() == ']' {
			c.pos++
			return list, nil
		}
		if c.peek() == '[' {
			return Value{}, c.errf("nested lists are not supported")
		}
		start := c.pos
		v, err := parseValue(c)
		if err != nil {
			return Value{}, err
		}
		if len(list.List) > 0 && v.Kind != list.List[0].Kind {
			return Value{}, c.errAt(start, "list elements must all have the same type")
		}
		list.List = append(list.List, v)

		c.skipSpace()
		switch c.peek() {
		case ',':
			c.pos++
		case ']':
			c.pos++
			return list, nil
		default:
			return Value{}, c.errf("expected ',' or ']'")
		}
	}
}
