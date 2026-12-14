// Command-line tools are notoriously awkward to test when main() talks to
// os.Args, os.Stdout and os.Exit directly. The standard trick, used all over
// the Go ecosystem, is to move everything into a function like
//
//	func Run(args []string, stdout, stderr io.Writer) int
//
// that returns the exit code. main becomes a one-liner (see
// cmd/minigrep/main.go) and tests call Run with bytes.Buffers.
//
// For flags, don't use the global flag.Parse (it reads os.Args and calls
// os.Exit on errors). Make your own set instead:
//
//	fs := flag.NewFlagSet("minigrep", flag.ContinueOnError)
//	fs.SetOutput(stderr)                  // errors go where the caller wants
//	verbose := fs.Bool("v", false, "...")
//	if err := fs.Parse(args); err != nil { ... }
//	rest := fs.Args()                     // positional arguments
//
// Read README.md for the exact behaviour, then implement parseArgs and Run
// here and search in search.go. Test files live in testdata/ - the go tool
// ignores that directory name, which makes it the conventional home for
// test fixtures.

package grep

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
)

const usage = "usage: minigrep [-i] [-v] [-c] [-n] [-F] pattern file..."

// options is the parsed command line.
type options struct {
	ignoreCase  bool // -i
	invert      bool // -v
	countOnly   bool // -c
	lineNumbers bool // -n
	fixed       bool // -F
	pattern     string
	files       []string
}

// parseArgs parses the command line. Flag errors are printed to stderr by the
// flag package itself; a missing pattern or file prints the usage line to
// stderr. Either way an error is returned.
func parseArgs(args []string, stderr io.Writer) (*options, error) {
	var o options
	fs := flag.NewFlagSet("minigrep", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.BoolVar(&o.ignoreCase, "i", false, "ignore case")
	fs.BoolVar(&o.invert, "v", false, "select non-matching lines")
	fs.BoolVar(&o.countOnly, "c", false, "print only a count of selected lines per file")
	fs.BoolVar(&o.lineNumbers, "n", false, "prefix each line with its line number")
	fs.BoolVar(&o.fixed, "F", false, "pattern is a fixed string, not a regexp")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if fs.NArg() < 2 {
		fmt.Fprintln(stderr, usage)
		return nil, errors.New("missing pattern or file")
	}
	o.pattern = fs.Arg(0)
	o.files = fs.Args()[1:]
	return &o, nil
}

// compile turns the pattern into a regexp, honouring -F and -i.
func (o *options) compile() (*regexp.Regexp, error) {
	pat := o.pattern
	if o.fixed {
		pat = regexp.QuoteMeta(pat)
	}
	if o.ignoreCase {
		pat = "(?i)" + pat
	}
	return regexp.Compile(pat)
}

// Run runs minigrep with the given arguments (without the program name) and
// returns the exit status: 0 if any line was selected, 1 if none was, and 2
// if there was any error - even if some lines were selected.
func Run(args []string, stdout, stderr io.Writer) int {
	o, err := parseArgs(args, stderr)
	if err != nil {
		return 2
	}
	re, err := o.compile()
	if err != nil {
		fmt.Fprintf(stderr, "minigrep: bad pattern: %v\n", err)
		return 2
	}

	selected, failed := 0, false
	for _, name := range o.files {
		n, err := searchFile(name, re, o, len(o.files) > 1, stdout)
		selected += n
		if err != nil {
			fmt.Fprintf(stderr, "minigrep: %v\n", err)
			failed = true
		}
	}
	switch {
	case failed:
		return 2
	case selected > 0:
		return 0
	default:
		return 1
	}
}

// searchFile opens name and searches it.
func searchFile(name string, re *regexp.Regexp, o *options, showName bool, out io.Writer) (int, error) {
	f, err := os.Open(name)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	prefix := ""
	if showName {
		prefix = name + ":"
	}
	n, err := search(f, re, o, prefix, out)
	if err != nil {
		return n, fmt.Errorf("%s: %w", name, err)
	}
	return n, nil
}
