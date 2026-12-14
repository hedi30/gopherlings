package journal

// This file checks that the tests clean up after themselves. Don't edit it.

import (
	"fmt"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	os.RemoveAll("out") // leftovers from earlier runs
	code := m.Run()
	if _, err := os.Stat("out"); err == nil {
		fmt.Println("FAIL: the tests left an out/ directory in the source tree; use t.TempDir()")
		os.RemoveAll("out")
		code = 1
	}
	if n := OpenCount(); n != 0 {
		fmt.Printf("FAIL: %d journal(s) still open after the tests; close them with t.Cleanup\n", n)
		code = 1
	}
	os.Exit(code)
}
