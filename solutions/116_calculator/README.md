# 116 calculator

An expression calculator built like a real language implementation:
**lexer -> recursive-descent parser -> tree-walking evaluator**, with error
messages that point at the exact byte where things went wrong.

```go
calc.Calc("2 * (x + 1) ^ 2", map[string]float64{"x": 2}) // 18, nil
calc.Calc("1 + * 2", nil)                                 // 4: unexpected "*"
calc.Calc("10 / (5 - 5)", nil)                            // 3: division by zero
```

## Grammar (loosest to tightest)

```
expr    = term    { ("+" | "-") term }          left-assoc
term    = unary   { ("*" | "/" | "%") unary }   left-assoc
unary   = ("-" | "+") unary | power
power   = primary [ "^" unary ]                 right-assoc
primary = Number | Ident | "(" expr ")"
```

Consequences worth knowing (the tests check all of them):

| input       | tree              | value |
|-------------|-------------------|-------|
| `1 - 2 - 3` | `((1 - 2) - 3)`   | -4    |
| `2 ^ 3 ^ 2` | `(2 ^ (3 ^ 2))`   | 512   |
| `-2 ^ 2`    | `(-(2 ^ 2))`      | -4    |
| `2 ^ -1`    | `(2 ^ (-1))`      | 0.5   |

## Tokens

- whitespace: space, `\t`, `\n`, `\r`
- Number: `[0-9]+(\.[0-9]+)?` - `3.` is an error at the `.`: `expected digit after '.'`
- Ident: `[A-Za-z_][A-Za-z0-9_]*`
- operators `+ - * / % ^ ( )`
- anything else: `unexpected character '$'` (use `%q` with a rune)
- the token list always ends with `EOF` at `Pos == len(src)`

## Errors

Every error is a `*calc.Error{Pos, Msg}` (byte offset, 0-based).

| situation                    | Pos                 | Msg                          |
|------------------------------|---------------------|------------------------------|
| token that does not fit      | that token          | `unexpected "*"` / `unexpected end of input` |
| missing `)`                  | token found instead | `expected ")"`               |
| leftover input (`1 2`)       | first leftover      | `unexpected "2"` (Parse does this, given) |
| unknown variable             | the variable        | `unknown variable "x"`       |
| `/` or `%` by zero           | the operator        | `division by zero`           |

## What to implement

- `token.go`: `Tokenize`
- `parser.go`: `expr`, `term`, `unary`, `power`, `primary` (the helpers `peek`, `next`,
  `unexpected` and the driver `Parse` are done)
- `eval.go`: `Eval` - a type switch over `*Num`, `*Var`, `*Unary`, `*Binary`.
  `%` is `math.Mod`, `^` is `math.Pow`.

## Tips

- Each grammar rule becomes one method that returns `(Node, error)`.
  `{ ... }` in the grammar is a `for` loop, `[ ... ]` is an `if`, `|` is a `switch`.
- Left-assoc: `x = &Binary{X: x, Y: y}` inside the loop. Right-assoc: recurse.
- `strconv.ParseFloat` turns the token text into a float64.
