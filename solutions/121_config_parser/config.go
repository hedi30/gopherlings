// Every real program eventually needs a config file, and every config
// parser lives or dies by its error messages. Compare:
//
//	error: invalid config
//	app.conf:7:9: unterminated string
//
// In this project you write a parser for a small INI/TOML-like format:
//
//	# comments start with '#'
//	name  = "gopherlings"
//	debug = true
//
//	[server]
//	host  = "localhost"     # -> key "server.host"
//	ports = [8080, 8443]
//
// Values are strings, integers, booleans, or one-line lists of these.
// The full grammar and the list of required error messages are in
// README.md. Every syntax error is a *ParseError carrying a line AND a
// column, so that editors and humans can jump straight to the problem.
//
// The parser works line by line. A small cursor type (scanner.go) tracks
// the position within the current line and knows how to build errors at
// that position. Then:
//
//   - parser.go: Parse, which handles comments, blank lines, section
//     headers and key = value lines
//   - value.go:  parsing one value (string with escapes, int, bool, list)
//   - config.go: (this file) the typed accessors used by the program
//
// Fill in the TODOs. The tests are long - they are the spec.

package config

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// ErrNotFound is wrapped by the accessors when a key does not exist.
var ErrNotFound = errors.New("key not found")

// Kind is the type of a Value.
type Kind int

const (
	String Kind = iota
	Int
	Bool
	List
)

func (k Kind) String() string {
	switch k {
	case String:
		return "string"
	case Int:
		return "int"
	case Bool:
		return "bool"
	case List:
		return "list"
	}
	return fmt.Sprintf("Kind(%d)", int(k))
}

// Value is one parsed value. Only the field matching Kind is meaningful.
type Value struct {
	Kind Kind
	Str  string
	Int  int64
	Bool bool
	List []Value
	Line int // line the value was defined on, for error messages
}

// Config is a parsed configuration. Keys are "name" for keys before the
// first section and "section.name" for keys inside a section.
type Config struct {
	values map[string]Value
}

// Keys returns all keys, sorted.
func (c *Config) Keys() []string {
	keys := make([]string, 0, len(c.values))
	for k := range c.values {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// Lookup returns the raw value stored under key.
func (c *Config) Lookup(key string) (Value, bool) {
	v, ok := c.values[key]
	return v, ok
}

// get returns the value under key if it has kind k. Otherwise it returns an
// error that wraps ErrNotFound for missing keys, or a type error like
//
//	config: key "port" (line 4) is string, not int
func (c *Config) get(key string, k Kind) (Value, error) {
	v, ok := c.values[key]
	if !ok {
		return Value{}, fmt.Errorf("config: %w: %q", ErrNotFound, key)
	}
	if v.Kind != k {
		return Value{}, fmt.Errorf("config: key %q (line %d) is %v, not %v", key, v.Line, v.Kind, k)
	}
	return v, nil
}

// String returns the string stored under key.
func (c *Config) String(key string) (string, error) {
	v, err := c.get(key, String)
	return v.Str, err
}

// Int returns the integer stored under key.
func (c *Config) Int(key string) (int64, error) {
	v, err := c.get(key, Int)
	return v.Int, err
}

// Bool returns the boolean stored under key.
func (c *Config) Bool(key string) (bool, error) {
	v, err := c.get(key, Bool)
	return v.Bool, err
}

// Strings returns the list of strings stored under key. An empty list is
// fine (and returns an empty, non-nil slice); a list of anything other than
// strings is a type error like
//
//	config: key "ports" (line 9) is a list of int, not a list of string
func (c *Config) Strings(key string) ([]string, error) {
	v, err := c.get(key, List)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(v.List))
	for _, e := range v.List {
		if e.Kind != String {
			return nil, fmt.Errorf("config: key %q (line %d) is a list of %v, not a list of string", key, v.Line, e.Kind)
		}
		out = append(out, e.Str)
	}
	return out, nil
}

// SectionKeys returns the keys of one section without the "section."
// prefix, sorted. A section with no keys, or one that does not exist,
// gives an empty slice.
func (c *Config) SectionKeys(section string) []string {
	prefix := section + "."
	var keys []string
	for _, k := range c.Keys() {
		if rest, ok := strings.CutPrefix(k, prefix); ok {
			keys = append(keys, rest)
		}
	}
	if keys == nil {
		keys = []string{}
	}
	return keys
}
