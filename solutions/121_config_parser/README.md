# 121 config_parser

A parser for a small INI/TOML-like config format, with precise `line:col`
error messages and typed accessors.

```go
cfg, err := config.Parse(src)
if err != nil {
	log.Fatalf("app.conf:%v", err) // app.conf:7:9: unterminated string
}
host, err := cfg.String("server.host")
ports, ok := cfg.Lookup("server.ports")
```

## Format

```
# comment                       blank lines and comment lines are ignored
name    = "gopherlings"         # comments may follow a value
retries = 3
debug   = true

[server]                        # keys below become "server.<key>"
host  = "localhost"
ports = [8080, 8443,]           # trailing comma ok
tags  = []                      # empty list ok
```

- Lines end in `\n` or `\r\n`. Spaces and tabs are allowed around everything.
- **Names** (keys and sections): `[A-Za-z_][A-Za-z0-9_-]*`.
- **Keys** before any section are top-level; inside `[s]` they are `s.key`.
- **Strings** are `"..."` on one line, with escapes `\"` `\\` `\n` `\t`. A `#` inside a string is just a character.
- **Ints** use `strconv.ParseInt(word, 10, 64)` (so `-42` is fine, overflow is not).
- **Bools** are `true` / `false`.
- **Lists** hold scalars of a single type, on one line. They cannot be nested.
- A **bare word** (anything that isn't a string or list) runs until a space, tab, `,`, `]`, `#` or the end of the line.

## Errors

`Parse` stops at the first error, which is always a `*ParseError{Line, Col, Msg}`.
Both numbers are 1-based, and Col counts bytes. The tests check the exact messages:

| input                | pos (line:col)              | message |
|----------------------|-----------------------------|---------|
| `name "x"`           | at `"`                      | `expected '='` |
| `= 3`, `9lives = 1`  | at line start (after spaces) | `expected key` |
| `port =`             | end of line                 | `expected value` |
| `port = 80x`         | at the word                 | `invalid value "80x"` |
| `a = 1 2`            | at `2`                      | `unexpected text after value` |
| `s = "abc`           | at the opening `"`          | `unterminated string` |
| `s = "a\qb"`         | at the `\`                  | `unknown escape \q` |
| `a = 1` twice        | at the second key           | `duplicate key "a" (first defined on line 1)` |
| `[s]` twice          | at the second `[`           | `duplicate section "s" (first defined on line 1)` |
| `[`, `[ ]`           | where the name should be    | `expected section name` |
| `[a b]`, `[a`        | at `b` / end of line        | `expected ']'` |
| `[a] x`              | at `x`                      | `unexpected text after section header` |
| `[1, 2` / `[1 2]`    | end of line / at `2`        | `expected ',' or ']'` |
| `[1, [2]]`           | at the inner `[`            | `nested lists are not supported` |
| `[1, "two"]`         | at `"two"`                  | `list elements must all have the same type` |

## Accessors (`config.go`)

`String`, `Int`, `Bool`, `Keys`, `Lookup` and `SectionKeys` are done. You write:

- `get`: a missing key wraps `ErrNotFound` (`fmt.Errorf("...%w...", ErrNotFound, ...)`).
  The wrong kind gives `config: key "port" (line 1) is string, not int`.
- `Strings`: a list of strings, as an empty non-nil slice for `[]`. For any other element kind:
  `config: key "nums" (line 2) is a list of int, not a list of string`.

## What to implement

- `parser.go`: `Parse` (`parseSection` is done; read it to see how the cursor works)
- `value.go`: `parseValue`, `parseString`, `parseList`
- `config.go`: `get`, `Strings`

The `cursor` in `scanner.go` is done. Look at `errf`/`errAt`, `skipSpace`, `done`, `peek` and `name`.
