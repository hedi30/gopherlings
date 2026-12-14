package size

// This file checks that your tests use subtests. Don't edit it.

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
)

var (
	mu   sync.Mutex
	seen = map[string]bool{}
)

// checkName fails unless it is called from inside the subtest for case name.
func checkName(t *testing.T, name string) {
	t.Helper()
	want := "TestParseSize/" + strings.ReplaceAll(name, " ", "_")
	if t.Name() != want {
		t.Fatalf("case %q ran inside test %q; want it in its own subtest %q (use t.Run(tc.name, ...))",
			name, t.Name(), want)
	}
	mu.Lock()
	seen[name] = true
	mu.Unlock()
}

// TestMain wraps the whole test run, so it can check what happened afterwards.
func TestMain(m *testing.M) {
	code := m.Run()
	if f := flag.Lookup("test.run"); code == 0 && f != nil && f.Value.String() == "" {
		for _, tc := range sizeTests {
			if !seen[tc.name] {
				fmt.Printf("FAIL: case %q never ran as a subtest\n", tc.name)
				code = 1
			}
		}
	}
	os.Exit(code)
}
