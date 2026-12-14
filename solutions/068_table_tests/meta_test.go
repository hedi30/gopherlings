package slug

// This file tests YOUR tests. Don't edit it.
//
// Each mutant below is a Slugify with one realistic bug. A good table has
// at least one case on which each mutant gives the wrong answer.

import (
	"strings"
	"testing"
)

func mutant(s string, lower, digits, collapse, trim bool) string {
	if lower {
		s = strings.ToLower(s)
	}
	dashes := func(n int) string {
		if collapse {
			n = 1
		}
		return strings.Repeat("-", n)
	}
	var b strings.Builder
	pending := 0
	for _, r := range s {
		if ('a' <= r && r <= 'z') || (digits && '0' <= r && r <= '9') {
			if pending > 0 && (b.Len() > 0 || !trim) {
				b.WriteString(dashes(pending))
			}
			pending = 0
			b.WriteRune(r)
		} else {
			pending++
		}
	}
	if pending > 0 && !trim {
		b.WriteString(dashes(pending))
	}
	return b.String()
}

var mutants = []struct {
	bug string
	fn  func(string) string
}{
	{"forgets to lower-case letters", func(s string) string { return mutant(s, false, true, true, true) }},
	{"drops digits", func(s string) string { return mutant(s, true, false, true, true) }},
	{"writes one '-' per separator character instead of one per run", func(s string) string { return mutant(s, true, true, false, true) }},
	{"keeps '-' at the start and end", func(s string) string { return mutant(s, true, true, true, false) }},
}

func TestTableIsCorrect(t *testing.T) {
	seen := map[string]bool{}
	for _, tc := range slugTests {
		if tc.name == "" || seen[tc.name] {
			t.Errorf("case %q: every case needs a unique, non-empty name", tc.name)
		}
		seen[tc.name] = true
		if got := Slugify(tc.in); got != tc.want {
			t.Errorf("case %q has the wrong want: Slugify(%q) = %q, not %q", tc.name, tc.in, got, tc.want)
		}
	}
}

func TestTableCatchesBugs(t *testing.T) {
	for _, m := range mutants {
		caught := false
		for _, tc := range slugTests {
			if m.fn(tc.in) != tc.want {
				caught = true
				break
			}
		}
		if !caught {
			t.Errorf("no case in slugTests catches a Slugify that %s", m.bug)
		}
	}
}
