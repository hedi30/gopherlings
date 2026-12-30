# gopherlings ʕ◔ϖ◔ʔ

Learn Go by fixing 122 small broken programs, from `Hello, gopher!` to your first pull request.
Like rustlings, but for Go.

## Install (Linux and macOS)

```sh
curl -fsSL https://raw.githubusercontent.com/hedi30/gopherlings/main/install.sh | sh
```

This puts the course in `~/gopherlings`, installs Go if you don't have it, and adds the `gopherlings` command.
Already cloned the repo? Run `./install.sh` in it instead.

## Learn

1. Open a new terminal and type `gopherlings`.
2. Open the file it names in your editor, read the comments, fix the code and save.
3. It checks again on every save, and moves on when the exercise passes.

When something is wrong, it shows you where and why:

```
✗ Go can't compile this yet

  main.go, line 20
    20 │ year = 2009
         ^
    undefined: year
    → Go does not know "year". It was never declared, is misspelled, or needs an import.
```

If the exercise has tests, fix the code, not the tests (except in the Testing chapter).

## Commands

| Command | What it does |
|---|---|
| `gopherlings` | start, or continue where you left off |
| `gopherlings hint` | show a hint |
| `gopherlings list` | show all exercises and your progress |
| `gopherlings reset 7` | start exercise 7 over |
| `gopherlings solution 7` | show the solution of exercise 7 |
| `gopherlings help` | show all commands |

## Update

Run `git pull` and then `./install.sh` in the course folder. Your progress is kept.

## More

- [CONTRIBUTING-TO-GO.md](CONTRIBUTING-TO-GO.md): your first real pull request, for when you finish
- [AUTHORING.md](AUTHORING.md): how to write new exercises
