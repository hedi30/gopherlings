# Writing gopherlings exercises

gopherlings works like rustlings and ziglings. The learner runs `go run ./cmd/gopherlings`.
The runner finds the first unfinished exercise, checks it, and shows the result.
Each time the learner saves, it checks again. Once the exercise passes, the runner moves on to the next one.

## Files

```
info/NN_chapter.json            exercise metadata, one JSON array per chapter
exercises/NNN_snake_name/...    what the learner gets: broken on purpose
solutions/NNN_snake_name/...    the same files, fixed
```

- `go.mod` declares a single module, `gopherlings`, using Go 1.27 (`go1.27.5` is installed).
  Use only the **standard library**. No third-party modules and no network access.
- Each exercise directory is its own package. Run-mode exercises use `package main`.
  Test-mode exercises use a package named after the topic, such as `package maps`.
  Subpackages (`exercises/105_x/internal/store`) work. Import them as `gopherlings/exercises/105_x/internal/store`.
  The copy under `solutions/` imports `gopherlings/solutions/105_x/...` instead. Only that import line may differ between the two copies.
- Keep the solution as close to the exercise as possible. Copy it, then fix only what the learner has to fix.
  Keep the teaching comments in the solution too.

## info JSON fields

```json
{
  "name": "017_arrays",                 // must equal the directory name
  "chapter": "02 Collections & Strings",// same string for every exercise in the chapter
  "mode": "run" | "test",
  "output": "exact expected stdout",    // run mode only. Trailing spaces and newlines are ignored
  "stdin": "...", "args": ["..."],      // optional, run mode
  "race": true,                         // optional, test mode: go test -race
  "gofmt": true,                        // optional: files must also be gofmt-clean
  "editable_tests": true,               // the learner must edit *_test.go (testing chapter)
  "pass_as_is": true,                   // compiles and passes as given. Only the marker gates it (rare)
  "hint": "..."                         // required. Short, concrete, and can be several lines.
}
```

The runner checks, in order: `go vet ./<dir>/...` (this also catches compile errors), then gofmt if requested.
After that, it either builds and runs the program and compares stdout (10s limit),
or runs `go test -count=1 [-race] ./<dir>/...` (45s limit).

## Rules for a good exercise

1. **The exercise must fail as given.** That can be a compile error, a vet error, wrong output, or a failing test.
   The solution must pass. `go run ./cmd/gopherlings dev check 017-030` enforces both, and also checks that
   test files are identical in the two copies, unless `editable_tests` is set.
2. **Teach, then ask.** Open the main file with a comment block of 5 to 25 lines that explains the concept,
   with tiny examples, in the friendly and slightly playful tone of ziglings and rustlings.
   Then say clearly what to fix. Comments marked `// TODO` or `// FIX ME` can point to the exact spot.
3. **One main idea per exercise**, and a small amount of work. Fixing an exercise should take 1 to 10 minutes.
   Quizzes and capstones can be bigger.
4. **Point out what trips people up in Go**: nil maps, aliasing after append, loop variables, the nil interface,
   unused imports, shadowing with `:=`, map iteration order, deadlocks, data races, and so on.
   Also teach what real codebases do: early returns, `if err != nil`, small interfaces,
   `MixedCaps`, doc comments, table-driven tests.
5. **Run-mode output must be deterministic.** Never print map iteration order, timings, addresses or
   goroutine scheduling order. Sort or collect results first.
6. **Test mode**: the test file is the spec. Write clear failure messages
   (`t.Errorf("Sum(%v) = %d, want %d", in, got, want)`). The tests should be impossible to pass by accident,
   and a lazy or wrong fix should not get through. Put the learner's code in a non-test file.
7. Comments must not give the answer away word for word. Put it in the hint instead.
8. Do not use `// I AM NOT DONE` unless `pass_as_is` is set. Exercises are gated by failing, not by the marker.
9. Format with gofmt (`gofmt -w solutions/...`) and make sure `go vet` is clean on solutions.
   An exercise is often deliberately not gofmt-clean or vet-clean.
10. Concurrency tests must be deterministic and fast: no `time.Sleep` races, a few hundred milliseconds at most.

Look at `exercises/001_hello`, `002_variables` and `003_functions`, and at `info/01_basics.json`, for the format.
