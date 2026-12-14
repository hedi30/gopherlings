package config

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

const sample = `# gopherlings config
name    = "gopherlings"
debug   = true
retries = 3        # how often to retry
offset  = -42
motto   = "say \"hi\"\tand\\or\nbye"

[server]
host  = "localhost"
ports = [8080, 8443,]
tags  = [ "a" , "b#not-a-comment" ]
empty = []

[feature-flags]
dark_mode = false
`

func mustParse(t *testing.T, src string) *Config {
	t.Helper()
	cfg, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	if cfg == nil {
		t.Fatal("Parse returned a nil *Config")
	}
	return cfg
}

func TestParseSample(t *testing.T) {
	cfg := mustParse(t, sample)

	wantKeys := []string{
		"debug", "feature-flags.dark_mode", "motto", "name", "offset", "retries",
		"server.empty", "server.host", "server.ports", "server.tags",
	}
	if got := cfg.Keys(); !slices.Equal(got, wantKeys) {
		t.Fatalf("Keys() =\n  %q\nwant\n  %q", got, wantKeys)
	}

	if s, err := cfg.String("name"); err != nil || s != "gopherlings" {
		t.Errorf(`String("name") = (%q, %v)`, s, err)
	}
	if s, err := cfg.String("motto"); err != nil || s != "say \"hi\"\tand\\or\nbye" {
		t.Errorf(`String("motto") = (%q, %v), escapes not decoded correctly`, s, err)
	}
	if b, err := cfg.Bool("debug"); err != nil || !b {
		t.Errorf(`Bool("debug") = (%v, %v)`, b, err)
	}
	if b, err := cfg.Bool("feature-flags.dark_mode"); err != nil || b {
		t.Errorf(`Bool("feature-flags.dark_mode") = (%v, %v)`, b, err)
	}
	if n, err := cfg.Int("retries"); err != nil || n != 3 {
		t.Errorf(`Int("retries") = (%v, %v), want 3 (comment after the value!)`, n, err)
	}
	if n, err := cfg.Int("offset"); err != nil || n != -42 {
		t.Errorf(`Int("offset") = (%v, %v), want -42`, n, err)
	}
	if s, err := cfg.String("server.host"); err != nil || s != "localhost" {
		t.Errorf(`String("server.host") = (%q, %v)`, s, err)
	}
	if tags, err := cfg.Strings("server.tags"); err != nil || !slices.Equal(tags, []string{"a", "b#not-a-comment"}) {
		t.Errorf(`Strings("server.tags") = (%q, %v), want ["a" "b#not-a-comment"] ('#' inside a string is not a comment)`, tags, err)
	}
	if e, err := cfg.Strings("server.empty"); err != nil || e == nil || len(e) != 0 {
		t.Errorf(`Strings("server.empty") = (%#v, %v), want an empty non-nil slice`, e, err)
	}

	ports, ok := cfg.Lookup("server.ports")
	if !ok || ports.Kind != List || len(ports.List) != 2 ||
		ports.List[0].Kind != Int || ports.List[0].Int != 8080 || ports.List[1].Int != 8443 {
		t.Errorf(`Lookup("server.ports") = %+v, want a list of ints [8080 8443]`, ports)
	}
	if ports.Line != 10 {
		t.Errorf(`server.ports Line = %d, want 10`, ports.Line)
	}

	if got := cfg.SectionKeys("server"); !slices.Equal(got, []string{"empty", "host", "ports", "tags"}) {
		t.Errorf(`SectionKeys("server") = %q`, got)
	}
	if got := cfg.SectionKeys("nope"); got == nil || len(got) != 0 {
		t.Errorf(`SectionKeys("nope") = %#v, want empty non-nil slice`, got)
	}
}

func TestParseEdgeCases(t *testing.T) {
	cfg := mustParse(t, "")
	if len(cfg.Keys()) != 0 {
		t.Errorf("empty input has keys %q", cfg.Keys())
	}
	cfg = mustParse(t, "a=1\r\n\r\n  # indented comment\r\n\tb\t=\t\"x\"   \r\n[s]\nc=[ ]")
	if n, _ := cfg.Int("a"); n != 1 {
		t.Errorf(`CRLF input: Int("a") = %d, want 1`, n)
	}
	if s, _ := cfg.String("b"); s != "x" {
		t.Errorf(`tabs around '=': String("b") = %q, want "x"`, s)
	}
	if v, ok := cfg.Lookup("s.c"); !ok || v.Kind != List || len(v.List) != 0 {
		t.Errorf(`Lookup("s.c") = %+v, want an empty list`, v)
	}
	cfg = mustParse(t, "[only]\n")
	if len(cfg.Keys()) != 0 {
		t.Errorf("section with no keys produced keys %q", cfg.Keys())
	}
	cfg = mustParse(t, `x = ""`)
	if s, err := cfg.String("x"); err != nil || s != "" {
		t.Errorf(`String("x") = (%q, %v), want ("", nil)`, s, err)
	}
	cfg = mustParse(t, "big = 9223372036854775807\n[a]\nk = 1\n[b]\nk = 2")
	if n, _ := cfg.Int("big"); n != 9223372036854775807 {
		t.Errorf("max int64 parsed as %d", n)
	}
	if a, _ := cfg.Int("a.k"); a != 1 {
		t.Errorf(`same key in different sections: Int("a.k") = %d, want 1`, a)
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		src       string
		line, col int
		msg       string
	}{
		{"name \"x\"", 1, 6, "expected '='"},
		{"= 3", 1, 1, "expected key"},
		{"9lives = 1", 1, 1, "expected key"},
		{"ok = 1\n\nport =", 3, 7, "expected value"},
		{"port = # nothing", 1, 8, "expected value"},
		{"port = 80x", 1, 8, `invalid value "80x"`},
		{"on = yes", 1, 6, `invalid value "yes"`},
		{"n = 99999999999999999999", 1, 5, `invalid value "99999999999999999999"`},
		{"a = 1 2", 1, 7, "unexpected text after value"},
		{`a = "x" "y"`, 1, 9, "unexpected text after value"},
		{`s = "abc`, 1, 5, "unterminated string"},
		{`s = "abc\"`, 1, 5, "unterminated string"},
		{`s = "a\qb"`, 1, 7, `unknown escape \q`},
		{"a = 1\na = 2", 2, 1, `duplicate key "a" (first defined on line 1)`},
		{"[s]\n  k = 1\n[t]\nk = 1\n[s2]\n\nk = 3\n", 0, 0, ""}, // not an error: different sections
		{"[s]\nk = 1\n[s]\n", 3, 1, `duplicate section "s" (first defined on line 1)`},
		{"[", 1, 2, "expected section name"},
		{"[ ]", 1, 3, "expected section name"},
		{"[a b]", 1, 4, "expected ']'"},
		{"[a", 1, 3, "expected ']'"},
		{"[a] x", 1, 5, "unexpected text after section header"},
		{"l = [1, 2", 1, 10, "expected ',' or ']'"},
		{"l = [1 2]", 1, 8, "expected ',' or ']'"},
		{"l = [1, [2]]", 1, 9, "nested lists are not supported"},
		{`l = [1, "two"]`, 1, 9, "list elements must all have the same type"},
		{"l = [1,,2]", 1, 8, "expected value"},
		{"l = [\"a]", 1, 6, "unterminated string"},
	}
	for _, tt := range tests {
		_, err := Parse(tt.src)
		if tt.msg == "" {
			if err != nil {
				t.Errorf("Parse(%q) = %v, want no error", tt.src, err)
			}
			continue
		}
		if err == nil {
			t.Errorf("Parse(%q) succeeded, want error %d:%d: %s", tt.src, tt.line, tt.col, tt.msg)
			continue
		}
		var pe *ParseError
		if !errors.As(err, &pe) {
			t.Errorf("Parse(%q) error %v is %T, want *ParseError", tt.src, err, err)
			continue
		}
		if pe.Line != tt.line || pe.Col != tt.col || pe.Msg != tt.msg {
			t.Errorf("Parse(%q)\n got error %d:%d: %s\nwant error %d:%d: %s", tt.src, pe.Line, pe.Col, pe.Msg, tt.line, tt.col, tt.msg)
		}
	}
}

func TestParseErrorString(t *testing.T) {
	e := &ParseError{Line: 7, Col: 9, Msg: "unterminated string"}
	if got := e.Error(); got != "7:9: unterminated string" {
		t.Errorf("Error() = %q", got)
	}
}

func TestAccessorErrors(t *testing.T) {
	cfg := mustParse(t, "port = \"8080\"\nnums = [1, 2]\n")

	if _, err := cfg.String("missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf(`String("missing") error = %v, want one wrapping ErrNotFound`, err)
	}
	for name, err := range map[string]error{
		"Int":     func() error { _, err := cfg.Int("missing"); return err }(),
		"Bool":    func() error { _, err := cfg.Bool("missing"); return err }(),
		"Strings": func() error { _, err := cfg.Strings("missing"); return err }(),
	} {
		if !errors.Is(err, ErrNotFound) {
			t.Errorf(`%s("missing") error = %v, want one wrapping ErrNotFound`, name, err)
		}
	}

	_, err := cfg.Int("port")
	if err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf(`Int("port") error = %v, want a type error (not ErrNotFound)`, err)
	}
	if want := `config: key "port" (line 1) is string, not int`; err.Error() != want {
		t.Errorf("type error = %q, want %q", err, want)
	}

	_, err = cfg.Strings("nums")
	if want := `config: key "nums" (line 2) is a list of int, not a list of string`; err == nil || err.Error() != want {
		t.Errorf(`Strings("nums") error = %v, want %q`, err, want)
	}
	if _, err := cfg.Strings("port"); err == nil || !strings.Contains(err.Error(), "is string, not list") {
		t.Errorf(`Strings("port") error = %v, want "... is string, not list"`, err)
	}
}
