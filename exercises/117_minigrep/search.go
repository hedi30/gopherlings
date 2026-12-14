package grep

import (
	"io"
	"regexp"
)

// search reads r line by line and writes the selected lines to out. A line is
// selected if it matches re, or - with -v - if it does not. Each output line
// is prefix, then "N:" if -n is set (N counts from 1), then the line itself.
// With -c, nothing is printed per line; instead one line prefix+count is
// written at the end (-n is ignored). search returns the number of selected
// lines and any read error.
func search(r io.Reader, re *regexp.Regexp, o *options, prefix string, out io.Writer) (int, error) {
	// TODO: scan line by line, count line numbers, decide which lines are selected.
	panic("TODO")
}
