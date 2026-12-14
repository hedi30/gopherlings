package config

import "strings"

// Parse parses a whole config file. It stops at the first error, which is
// always a *ParseError. Lines may end in "\n" or "\r\n".
func Parse(src string) (*Config, error) {
	cfg := &Config{values: make(map[string]Value)}
	sections := map[string]int{} // section name -> line it was opened on
	section := ""

	for i, text := range strings.Split(src, "\n") {
		c := &cursor{text: strings.TrimSuffix(text, "\r"), line: i + 1}
		if c.done() {
			continue // blank line or comment
		}

		if c.peek() == '[' {
			start := c.pos
			name, err := parseSection(c)
			if err != nil {
				return nil, err
			}
			if first, dup := sections[name]; dup {
				return nil, c.errAt(start, "duplicate section %q (first defined on line %d)", name, first)
			}
			sections[name] = c.line
			section = name
			continue
		}

		keyPos := c.pos
		key := c.name()
		if key == "" {
			return nil, c.errf("expected key")
		}
		c.skipSpace()
		if c.peek() != '=' {
			return nil, c.errf("expected '='")
		}
		c.pos++
		v, err := parseValue(c)
		if err != nil {
			return nil, err
		}
		if !c.done() {
			return nil, c.errf("unexpected text after value")
		}

		if section != "" {
			key = section + "." + key
		}
		if prev, dup := cfg.values[key]; dup {
			return nil, c.errAt(keyPos, "duplicate key %q (first defined on line %d)", key, prev.Line)
		}
		cfg.values[key] = v
	}
	return cfg, nil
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
