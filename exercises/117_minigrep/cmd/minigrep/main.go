// Command minigrep is a tiny grep. All the logic lives in package grep, so
// main is a one-liner - try it:
//
//	go run ./exercises/117_minigrep/cmd/minigrep -n gopher exercises/117_minigrep/testdata/poem.txt
package main

import (
	"os"

	grep "gopherlings/exercises/117_minigrep"
)

func main() {
	os.Exit(grep.Run(os.Args[1:], os.Stdout, os.Stderr))
}
