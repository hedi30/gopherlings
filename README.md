# gopherlings ʕ◔ϖ◔ʔ

Learn Go by fixing small broken programs, the same way rustlings and ziglings teach Rust and Zig.
The course goes from `Hello, gopher!` all the way to sending your first pull request to a real Go project.

## Start

```sh
cd ~/dev/gopherlings
go run ./cmd/gopherlings
```

Or install the runner once and call it from anywhere inside this repo:

```sh
go install ./cmd/gopherlings     # puts it in ~/go/bin (add that to your PATH)
gopherlings
```

Watch mode shows the current exercise and the reason it fails. Open that file in your editor, fix it, and save.
The runner checks it again on every save, and moves on to the next exercise once it passes.

| Command | What it does |
|---|---|
| `gopherlings` | watch mode |
| `gopherlings list` | all exercises, with ✓ for the ones you finished |
| `gopherlings hint [ex]` | hint for the current exercise, or the given one |
| `gopherlings run [ex]` | check one exercise once |
| `gopherlings verify` | check everything again and rebuild your progress |
| `gopherlings reset <ex>` | restore an exercise you broke to its original state |
| `gopherlings solution [ex]` | show the reference solution. Try the hint first! |

`ex` can be a number (`42`) or a name (`042_type_switch`).
In watch mode you can type `h`, `l`, `r` or `q` and press Enter.

## Kinds of exercises

- **run**: a `package main` program. It has to compile and print exactly the expected output.
- **test**: a package with `_test.go` files. **The tests are the spec.** Read them, then fix the code, not the tests.
  The exception is the Testing chapter, where writing tests is the exercise.

Every exercise is checked with `go vet` as well, the same way CI checks a real project.
A few exercises also have to pass `gofmt`.

## Chapters

| # | Chapter | You will learn |
|---|---|---|
| 01 | Basics | variables, constants, types, fmt, control flow, functions, defer, closures |
| 02 | Collections & Strings | arrays, slices (and their traps), maps, strings, runes, UTF-8 |
| 03 | Structs, Pointers & Methods | value vs pointer semantics, receivers, embedding |
| 04 | Interfaces | implicit interfaces, Stringer, type switches, io.Reader, the nil-interface trap |
| 05 | Errors | errors as values, wrapping, `errors.Is/As`, panic/recover |
| 06 | Generics & Iterators | type parameters, constraints, `iter.Seq`, range-over-func |
| 07 | Testing | table tests, subtests, examples, fakes, httptest, fuzzing, benchmarks |
| 08 | Concurrency | goroutines, channels, select, mutexes, the race detector, context |
| 09 | Standard Library & I/O | io, bufio, files, JSON, time, flag, net/http, slog, templates, embed |
| 10 | Idioms & Contributing | gofmt, vet, doc comments, package layout, options, your first PR |
| 11 | Capstone Projects | LRU cache, rate limiter, parser, grep, KV store, crawler, pub/sub, job queue |

When you finish, read [CONTRIBUTING-TO-GO.md](CONTRIBUTING-TO-GO.md), which covers your first real contribution.

## Git

The repo has a `pristine` tag that `reset` uses. Commit your progress as often as you like.
`.gopherlings-state.json` records which exercises you have finished and is ignored by git.

Writing more exercises? See [AUTHORING.md](AUTHORING.md) and run `gopherlings dev check`.
