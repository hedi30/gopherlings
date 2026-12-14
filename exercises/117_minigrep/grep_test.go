package grep

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
)

const (
	poem  = "testdata/poem.txt"
	notes = "testdata/notes.txt"
	empty = "testdata/empty.txt"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantOut    string
		wantErrHas string // substring of stderr; "" means stderr must be empty
		wantCode   int
	}{
		{
			name:     "simple match",
			args:     []string{"gopher", poem},
			wantOut:  "a gopher waits where the select cases go.\n",
			wantCode: 0,
		},
		{
			name:     "regexp",
			args:     []string{"go(routines|\\.)", poem},
			wantOut:  "In the land of goroutines, the channels flow,\na gopher waits where the select cases go.\n",
			wantCode: 0,
		},
		{
			name:     "ignore case",
			args:     []string{"-i", "gopher", poem},
			wantOut:  "The Gopher's Lament\na gopher waits where the select cases go.\n",
			wantCode: 0,
		},
		{
			name:     "line numbers",
			args:     []string{"-n", "-i", "the ", poem},
			wantOut:  "1:The Gopher's Lament\n2:In the land of goroutines, the channels flow,\n3:a gopher waits where the select cases go.\n6:THE END\n",
			wantCode: 0,
		},
		{
			name:     "invert",
			args:     []string{"-v", "the", poem},
			wantOut:  "The Gopher's Lament\nTHE END\n", // "they" contains "the"!
			wantCode: 0,
		},
		{
			name:     "invert with line numbers",
			args:     []string{"-v", "-n", "o", poem},
			wantOut:  "6:THE END\n",
			wantCode: 0,
		},
		{
			name:     "count",
			args:     []string{"-c", "the", poem},
			wantOut:  "4\n",
			wantCode: 0,
		},
		{
			name:     "count ignores -n",
			args:     []string{"-c", "-n", "-v", "the", poem},
			wantOut:  "2\n",
			wantCode: 0,
		},
		{
			name:     "count of nothing is still printed",
			args:     []string{"-c", "zebra", poem},
			wantOut:  "0\n",
			wantCode: 1,
		},
		{
			name:     "no match",
			args:     []string{"zebra", poem},
			wantOut:  "",
			wantCode: 1,
		},
		{
			name:     "fixed string",
			args:     []string{"-F", "1.18 arrived (and", poem},
			wantOut:  "then Go 1.18 arrived (and now we know).\n",
			wantCode: 0,
		},
		{
			name:     "fixed string: dot is not a wildcard",
			args:     []string{"-F", "1x18", poem},
			wantOut:  "",
			wantCode: 1,
		},
		{
			name:     "fixed string with -i",
			args:     []string{"-F", "-i", "the end", poem},
			wantOut:  "THE END\n",
			wantCode: 0,
		},
		{
			name:     "regexp dot is a wildcard",
			args:     []string{"1.18", poem},
			wantOut:  "then Go 1.18 arrived (and now we know).\n",
			wantCode: 0,
		},
		{
			name:     "several files get a name prefix",
			args:     []string{"-n", "the", poem, notes},
			wantOut:  poem + ":2:In the land of goroutines, the channels flow,\n" + poem + ":3:a gopher waits where the select cases go.\n" + poem + ":4:No generics, they said, for a decade or so,\n" + poem + ":5:then Go 1.18 arrived (and now we know).\n" + notes + ":2:the race detector is your friend\n",
			wantCode: 0,
		},
		{
			name:     "several files with -c",
			args:     []string{"-c", "the", poem, notes, empty},
			wantOut:  poem + ":4\n" + notes + ":1\n" + empty + ":0\n",
			wantCode: 0,
		},
		{
			name:     "empty file",
			args:     []string{"-v", "x", empty},
			wantOut:  "",
			wantCode: 1,
		},
		{
			name:       "missing file is reported, others still searched, exit 2",
			args:       []string{"friend", "testdata/nope.txt", notes},
			wantOut:    notes + ":the race detector is your friend\n",
			wantErrHas: "minigrep: open testdata/nope.txt:",
			wantCode:   2,
		},
		{
			name:       "bad regexp",
			args:       []string{"a(b", poem},
			wantErrHas: "minigrep: bad pattern:",
			wantCode:   2,
		},
		{
			name:       "no arguments",
			args:       nil,
			wantErrHas: "usage: minigrep",
			wantCode:   2,
		},
		{
			name:       "pattern but no file",
			args:       []string{"-i", "x"},
			wantErrHas: "usage: minigrep",
			wantCode:   2,
		},
		{
			name:       "unknown flag",
			args:       []string{"-z", "x", poem},
			wantErrHas: "flag provided but not defined: -z",
			wantCode:   2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := Run(tt.args, &out, &errOut)
			if code != tt.wantCode {
				t.Errorf("Run(%q) exit code = %d, want %d", tt.args, code, tt.wantCode)
			}
			if got := out.String(); got != tt.wantOut {
				t.Errorf("Run(%q) stdout:\n%s\nwant:\n%s", tt.args, got, tt.wantOut)
			}
			gotErr := errOut.String()
			switch {
			case tt.wantErrHas == "" && gotErr != "":
				t.Errorf("Run(%q) wrote to stderr: %q, want nothing", tt.args, gotErr)
			case tt.wantErrHas != "" && !strings.Contains(gotErr, tt.wantErrHas):
				t.Errorf("Run(%q) stderr = %q, want it to contain %q", tt.args, gotErr, tt.wantErrHas)
			}
		})
	}
}

func TestSearchReader(t *testing.T) {
	// search works on any io.Reader, not just files.
	in := strings.NewReader("alpha\nbeta\ngamma\n\nalphabet")
	var out bytes.Buffer
	o := &options{lineNumbers: true}
	n, err := search(in, regexp.MustCompile("^alpha"), o, "in:", &out)
	if err != nil {
		t.Fatalf("search error: %v", err)
	}
	if n != 2 {
		t.Errorf("search selected %d lines, want 2", n)
	}
	if want := "in:1:alpha\nin:5:alphabet\n"; out.String() != want {
		t.Errorf("search output = %q, want %q (a last line without \\n still counts)", out.String(), want)
	}
}
