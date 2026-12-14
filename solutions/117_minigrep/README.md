# 117 minigrep

A small but honest `grep` clone, written the way real Go CLIs are: all logic in
a testable `Run(args, stdout, stderr) int`, and a one-line `main`
(`cmd/minigrep/main.go`, already done).

```
$ go run ./exercises/117_minigrep/cmd/minigrep -n -i gopher exercises/117_minigrep/testdata/poem.txt
1:The Gopher's Lament
3:a gopher waits where the select cases go.
```

## Usage

```
minigrep [-i] [-v] [-c] [-n] [-F] pattern file...
```

Flags must come **before** the pattern (that is how Go's `flag` package works:
it stops at the first non-flag argument).

| flag | meaning                                                         |
|------|-----------------------------------------------------------------|
| `-i` | ignore case (prefix the regexp with `(?i)`)                     |
| `-v` | select lines that do **not** match                              |
| `-c` | print only the number of selected lines per file (`-n` ignored) |
| `-n` | prefix each line with its 1-based line number and `:`           |
| `-F` | the pattern is a fixed string (`regexp.QuoteMeta`)              |

The pattern is a Go `regexp` otherwise.

## Output

- Each selected line: `[file:][N:]line\n`.
- `file:` appears only when **more than one** file was given (also for `-c`: `file:3`).
- With `-c`, the count is printed even when it is 0.

## Errors and exit status

| situation                                   | stderr                                   | exit |
|---------------------------------------------|------------------------------------------|------|
| some line selected, no errors               | nothing                                  | 0    |
| no line selected, no errors                 | nothing                                  | 1    |
| unknown flag                                | the `flag` package's own message         | 2    |
| missing pattern or no files                 | the usage line                           | 2    |
| invalid regexp                              | `minigrep: bad pattern: <err>`           | 2    |
| a file cannot be opened/read                | `minigrep: <err>`, **keep going** with the other files | 2 |

## What to implement

- `grep.go`: `parseArgs` (use `flag.NewFlagSet` with `flag.ContinueOnError`),
  `options.compile`, `Run`. `searchFile` is done.
- `search.go`: `search`, which works on any `io.Reader`.

## Tips

- `fs.SetOutput(stderr)` so the flag package's messages land in the test's buffer.
- `bufio.Scanner` handles a last line without a trailing newline for you.
- "selected" means `matches != invert`.
