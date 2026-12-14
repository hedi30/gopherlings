package semver

import (
	"cmp"
	"strconv"
	"strings"
)

// Compare returns -1 if a < b, 0 if a == b and +1 if a > b, following
// SemVer 2.0.0 precedence rules. Build metadata is ignored.
func Compare(a, b Version) int {
	if c := cmp.Compare(a.Major, b.Major); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Minor, b.Minor); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Patch, b.Patch); c != 0 {
		return c
	}
	return comparePre(a.Pre, b.Pre)
}

// Less reports whether a has lower precedence than b.
func Less(a, b Version) bool {
	return Compare(a, b) < 0
}

// comparePre compares two lists of pre-release identifiers.
// A release (no identifiers) has higher precedence than any pre-release.
func comparePre(a, b []string) int {
	switch {
	case len(a) == 0 && len(b) == 0:
		return 0
	case len(a) == 0:
		return +1
	case len(b) == 0:
		return -1
	}
	for i := 0; i < len(a) && i < len(b); i++ {
		if c := compareIdentifier(a[i], b[i]); c != 0 {
			return c
		}
	}
	// All shared identifiers are equal: the longer list wins.
	return cmp.Compare(len(a), len(b))
}

// compareIdentifier compares one pair of pre-release identifiers.
// Numeric identifiers compare numerically and sort before alphanumeric ones.
func compareIdentifier(a, b string) int {
	aNum, bNum := isNumeric(a), isNumeric(b)
	switch {
	case aNum && bNum:
		x, _ := strconv.Atoi(a)
		y, _ := strconv.Atoi(b)
		return cmp.Compare(x, y)
	case aNum:
		return -1
	case bNum:
		return +1
	}
	return strings.Compare(a, b)
}
