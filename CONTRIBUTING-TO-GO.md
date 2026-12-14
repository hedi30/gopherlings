# From gopherlings to your first real Go contribution

You can now read and write Go. This guide covers the step from there to sending code that maintainers will merge.

## 1. Set up your toolbox

```sh
go install golang.org/x/tools/gopls@latest          # language server (your editor probably wants it)
go install honnef.co/go/tools/cmd/staticcheck@latest # the linter most projects trust
go install golang.org/x/vuln/cmd/govulncheck@latest  # known-vulnerability scanner
# Often used in CI:  golangci-lint (bundles many linters), see https://golangci-lint.run
```

Run these daily: `go build ./...`, `go test ./...`, `go test -race ./...`, `go vet ./...`, `gofmt -l .`

## 2. Pick a project

Choose something **you already use**. You'll understand its users, and you'll care about the code.
Good places to start:

- CLI tools: `cli/cli` (GitHub CLI), `charmbracelet/*` (bubbletea, glow, gum), `junegunn/fzf`, `jesseduffield/lazygit`
- Infrastructure: `caddyserver/caddy`, `prometheus/*`, `grafana/*`, `hashicorp/*`, `containerd/*`
- Libraries: `spf13/cobra`, `go-chi/chi`, `stretchr/testify`, `uber-go/zap`
- Go itself: `golang/go` and `golang/tools`. They use Gerrit and a CLA. Read https://go.dev/doc/contribute

Look for issue labels such as `good first issue`, `help wanted`, `NeedsFix` (golang/go), or `documentation`.

## 3. Read the codebase like a Go developer

1. Read `README`, `CONTRIBUTING.md`, and the `Makefile` or `magefile`. Also look at `.github/workflows/` to see **exactly what CI runs**.
2. Read `go.mod`: the module path, the Go version, and the dependencies.
3. Follow the layout: `cmd/<binary>/main.go` is the entry point. Code under `internal/` is private to the module.
   `pkg/` (when present) is the public API.
4. Use `go doc <pkg>` / `go doc <pkg>.<Symbol>`, and your editor's *go to definition* and *find references*.
5. Run the tests first: `go test ./...`. A green baseline means that a red test later was caused by you.
6. When you're lost, read the tests. They show how the authors meant the code to be used.

## 4. The contribution loop

```sh
gh repo fork owner/project --clone && cd project
git switch -c fix-issue-1234
# 1. reproduce the bug with a failing test (chapter 07 + exercise 112!)
# 2. fix it with the smallest change that works
# 3. go test ./... && go test -race ./... && go vet ./... && gofmt -l .
git commit -m "pkg/foo: handle empty input in Parse

Fixes #1234"
gh pr create
```

Many Go projects, including Go itself, write commit messages as `package: lowercase summary`. Check the git log first and match it.

## 5. What reviewers look for (everything you practiced)

- gofmt'd, vet-clean, lint-clean. This isn't negotiable.
- Errors are wrapped with context (`fmt.Errorf("open config: %w", err)`). They are lowercase and have no trailing punctuation.
- Errors are never dropped silently. If you ignore one, `_ =` shows you did it on purpose.
- Every exported identifier has a doc comment that starts with its name.
- New behaviour comes with tests, preferably table-driven. A bug fix comes with a regression test.
- Interfaces are small and live with the consumer. Functions accept interfaces and return concrete types.
- `context.Context` is the first parameter and is respected. No goroutine leaks. `-race` stays clean.
- The diff is small and focused. Put refactors in a separate PR. Don't reformat unrelated code.
- Don't add a dependency unless it's really needed.

## 6. Keep learning

- *Effective Go* and *Go Code Review Comments* (go.dev/wiki/CodeReviewComments): the review style guide, in practice
- *Google Go Style Guide* (google.github.io/styleguide/go)
- *Learn Go with Tests* (quii.gitbook.io/learn-go-with-tests)
- *100 Go Mistakes and How to Avoid Them* (Teiva Harsanyi)
- The Go blog (go.dev/blog), especially the posts on errors, context, generics and iterators
- Read the standard library's source. It's some of the clearest Go there is. Run `go doc -src strings.Builder`.

Good luck, gopher. ʕ◔ϖ◔ʔ
