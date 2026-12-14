package semver

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrInvalid is wrapped by every error that Parse returns.
var ErrInvalid = errors.New("invalid semantic version")

// Parse parses a version such as "1.2.3", "v1.2.3-beta.1" or
// "1.2.3+build.5". A leading "v" is allowed and dropped.
func Parse(s string) (Version, error) {
	rest := strings.TrimPrefix(s, "v")

	var v Version
	rest, v.Build, _ = strings.Cut(rest, buildSep)
	core, pre, hasPre := strings.Cut(rest, preSep)

	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return Version{}, fmt.Errorf("parse %q: want MAJOR.MINOR.PATCH: %w", s, ErrInvalid)
	}
	nums := []*int{&v.Major, &v.Minor, &v.Patch}
	for i, p := range parts {
		n, err := parseNumber(p)
		if err != nil {
			return Version{}, fmt.Errorf("parse %q: %w", s, err)
		}
		*nums[i] = n
	}

	if hasPre {
		ids, err := splitIdentifiers(pre)
		if err != nil {
			return Version{}, fmt.Errorf("parse %q: pre-release: %w", s, err)
		}
		v.Pre = ids
	}
	return v, nil
}

// MustParse is like Parse but panics on error. It is meant for constants
// and tests.
func MustParse(s string) Version {
	v, err := Parse(s)
	if err != nil {
		panic(err)
	}
	return v
}

// parseNumber parses a numeric version component. Leading zeros are not
// allowed by the spec.
func parseNumber(s string) (int, error) {
	if s == "" {
		return 0, fmt.Errorf("empty number: %w", ErrInvalid)
	}
	if len(s) > 1 && s[0] == '0' {
		return 0, fmt.Errorf("leading zero in %q: %w", s, ErrInvalid)
	}
	if !isNumeric(s) {
		return 0, fmt.Errorf("%q is not a number: %w", s, ErrInvalid)
	}
	return strconv.Atoi(s)
}

// splitIdentifiers splits a pre-release string like "rc.1" into its
// identifiers and checks that none of them is empty.
func splitIdentifiers(pre string) ([]string, error) {
	ids := strings.Split(pre, identSep)
	for _, id := range ids {
		if id == "" {
			return nil, fmt.Errorf("empty identifier in %q: %w", pre, ErrInvalid)
		}
	}
	return ids, nil
}

// isNumeric reports whether s is a non-empty string of ASCII digits.
func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
