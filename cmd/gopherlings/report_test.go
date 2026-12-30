package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var ansiRE = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func plain(s string) string { return ansiRE.ReplaceAllString(s, "") }

func wantParts(t *testing.T, got string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(plain(got), p) {
			t.Errorf("missing %q in:\n%s", p, plain(got))
		}
	}
}

// course creates a course with one exercise file and makes it the root.
func course(t *testing.T, file, content string) Exercise {
	t.Helper()
	root = t.TempDir()
	dir := filepath.Join(root, "exercises", "001_x")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return Exercise{Name: "001_x", Mode: "run"}
}

// Exercise 1 explains the marker in a comment. That comment must not count as
// the marker, or the learner is stuck there forever.
func TestMarkerInProseDoesNotCount(t *testing.T) {
	prose := "// delete the\n// \"I AM NOT DONE\" line below\n"
	course(t, "main.go", prose+"package main\n")
	dir := filepath.Join(root, "exercises")
	if hasMarker(dir) {
		t.Error("a comment that mentions the marker counts as the marker")
	}
	course(t, "main.go", prose+"// I AM NOT DONE\r\npackage main\n")
	if _, line, ok := findMarker(filepath.Join(root, "exercises")); !ok || line != 3 {
		t.Errorf("findMarker = line %d, %v, want line 3, true", line, ok)
	}
}

func TestReportProblems(t *testing.T) {
	e := course(t, "main.go", "package main\n\tyear = 2009\n")
	got := reportProblems(e, "# x\nvet: exercises/001_x/main.go:2:2: undefined: year\n", true)
	wantParts(t, got, "main.go, line 2", "2 │ year = 2009\n        ^\n", "undefined: year", `Go does not know "year"`)

	if got := reportProblems(e, "something new\n", true); got != "something new\n" {
		t.Errorf("unknown output was changed to %q", got)
	}
}

func TestReportTests(t *testing.T) {
	e := course(t, "x.go", "package x\n")
	title, got := reportTests(e, `debug line
--- FAIL: TestA (0.00s)
    --- FAIL: TestA/sub (0.00s)
        x_test.go:9: F("a, want b") = "x", want "y"
--- FAIL: TestB (0.00s)
    x_test.go:12: something else broke
FAIL
FAIL	gopherlings/exercises/001_x	0.002s
FAIL
`)
	if want := "It compiles, but 2 tests fail"; title != want {
		t.Errorf("title = %q, want %q", title, want)
	}
	wantParts(t, got, "✗ TestA/sub", `F("a, want b")`, `got   "x"`, `want  "y"`, "something else broke", "debug line")
}

func TestReportCrash(t *testing.T) {
	// The path differs from root on purpose: macOS has /tmp and /private/tmp.
	e := course(t, "main.go", "package main\n\ncounts[w]++\n")
	before, got, ok := reportCrash(e, "hi\npanic: assignment to entry in nil map\n\ngoroutine 1 [running]:\n"+
		"main.main()\n\t/private/My Files/exercises/001_x/main.go:3 +0x1d\n")
	if !ok || before != "hi\n" {
		t.Errorf("reportCrash: before = %q, ok = %v", before, ok)
	}
	wantParts(t, got, "main.go, line 3", "3 │ counts[w]++", "never created")
}

func TestReportOutput(t *testing.T) {
	got := reportOutput("one\ntwo\nThree\nfour", "one\n2\nthree")
	wantParts(t, got, "✓        one", "got    2", "want   two", "Only upper and lower case differ", "this line is missing")
}

func TestGotWant(t *testing.T) {
	tests := []struct{ msg, what, got, want string }{
		{`Sum([]int{1, 2}) = 4, want 3`, "Sum([]int{1, 2})", "4", "3"},
		{`after reset: got [a], want [b]`, "after reset", "[a]", "[b]"},
		{`GET /x: status 200, want 400`, "GET /x", "status 200", "400"},
		{"Keys = [b a],\nwant [a b]", "Keys", "[b a]", "[a b]"},
	}
	for _, tt := range tests {
		what, got, want, ok := gotWant(tt.msg)
		if !ok || what != tt.what || got != tt.got || want != tt.want {
			t.Errorf("gotWant(%q) = %q, %q, %q, %v", tt.msg, what, got, want, ok)
		}
	}
	if _, _, _, ok := gotWant("list has x, want it empty"); ok {
		t.Error("a plain sentence was split")
	}
}
