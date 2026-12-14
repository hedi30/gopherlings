# semver

A small, dependency-free Go library for parsing and comparing
[Semantic Versioning 2.0.0](https://semver.org) version strings.

```go
v, err := semver.Parse("v1.4.0-rc.2+build.77")
if err != nil {
	log.Fatal(err)
}
fmt.Println(v.Major, v.Minor, v.Patch, v.Pre) // 1 4 0 [rc 2]

semver.Compare(semver.MustParse("1.2.3"), semver.MustParse("1.10.0")) // -1

latest, ok := semver.Latest(versions, false) // highest stable release
```

## Features

- `Parse` / `MustParse`: accepts an optional leading `v`, pre-release
  identifiers (`-alpha.1`) and build metadata (`+sha.5114f85`).
- `Compare`: full SemVer 2.0.0 precedence, including numeric pre-release
  identifiers and "pre-release < release".
- `Sort` and `Latest` for slices of versions.

## Contributing

Bug reports and pull requests are welcome!

1. Open an issue first for anything bigger than a small fix.
2. Every bug fix needs a regression test that fails without the fix.
   Add it to `regression_test.go` and mention the issue number.
3. `gofmt -l .` must print nothing and `go vet ./...` must be clean.
4. Run the whole suite: `go test ./...`.
5. Keep the public API backwards compatible.
