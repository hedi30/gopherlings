package grep

import (
	"bufio"
	"fmt"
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
	sc := bufio.NewScanner(r)
	selected := 0
	for lineNo := 1; sc.Scan(); lineNo++ {
		line := sc.Text()
		if re.MatchString(line) == o.invert {
			continue
		}
		selected++
		if o.countOnly {
			continue
		}
		if o.lineNumbers {
			fmt.Fprintf(out, "%s%d:%s\n", prefix, lineNo, line)
		} else {
			fmt.Fprintf(out, "%s%s\n", prefix, line)
		}
	}
	if err := sc.Err(); err != nil {
		return selected, err
	}
	if o.countOnly {
		fmt.Fprintf(out, "%s%d\n", prefix, selected)
	}
	return selected, nil
}
