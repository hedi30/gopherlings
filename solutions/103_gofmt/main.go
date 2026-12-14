// Welcome to the last stretch: writing Go the way real projects expect it.
//
// Go has exactly one code style, and a tool enforces it: gofmt. Tabs for
// indentation, aligned struct fields and comments, sorted imports, spaces
// in the right places. Nobody argues about style in Go code review, because
// the answer is always "run gofmt". (Rust folks: it's rustfmt, but with no
// config file at all. Zig folks: like `zig fmt`.)
//
//	gofmt -l .        list files that are not formatted
//	gofmt -d file.go  show the diff it would apply
//	gofmt -w file.go  rewrite the file in place
//	go fmt ./...      gofmt -w over a whole module
//
// Most editors run it (or goimports, which also fixes your import list) on
// save. CI in nearly every Go repository fails a PR that is not gofmt-clean,
// so make it a habit before you push.
//
// This program already works - but it would never get merged. The runner
// checks gofmt for this exercise. Format the file (by hand if you enjoy
// pain, with gofmt if you are smart) and save.

package main

import (
	"fmt"
	"strings"
)

type contributor struct {
	name       string
	commits    int  // number of merged commits
	maintainer bool // can approve PRs
}

func main() {
	people := []contributor{
		{"rsc", 9000, true},
		{"newcomer", 1, false},
	}
	for _, p := range people {
		role := "contributor"
		if p.maintainer {
			role = "maintainer"
		}
		fmt.Printf("%-10s %-12s %d\n", p.name, role, p.commits)
	}
	fmt.Println(strings.Repeat("-", 20))
}
