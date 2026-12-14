package semver

import (
	"errors"
	"testing"
)

func TestParseValid(t *testing.T) {
	cases := []struct {
		in                  string
		major, minor, patch int
		canonical           string
	}{
		{"1.2.3", 1, 2, 3, "1.2.3"},
		{"v1.2.3", 1, 2, 3, "1.2.3"},
		{"0.0.0", 0, 0, 0, "0.0.0"},
		{"10.20.30", 10, 20, 30, "10.20.30"},
		{"1.0.0-alpha", 1, 0, 0, "1.0.0-alpha"},
		{"1.0.0-alpha.1", 1, 0, 0, "1.0.0-alpha.1"},
		{"1.0.0-rc.1+build.5", 1, 0, 0, "1.0.0-rc.1+build.5"},
		{"v2.1.0+sha.5114f85", 2, 1, 0, "2.1.0+sha.5114f85"},
	}
	for _, c := range cases {
		v, err := Parse(c.in)
		if err != nil {
			t.Errorf("Parse(%q): unexpected error %v", c.in, err)
			continue
		}
		if v.Major != c.major || v.Minor != c.minor || v.Patch != c.patch {
			t.Errorf("Parse(%q) = %d.%d.%d, want %d.%d.%d", c.in, v.Major, v.Minor, v.Patch, c.major, c.minor, c.patch)
		}
		if got := v.String(); got != c.canonical {
			t.Errorf("Parse(%q).String() = %q, want %q", c.in, got, c.canonical)
		}
	}
}

func TestParseInvalid(t *testing.T) {
	for _, in := range []string{"", "1", "1.2", "1.2.3.4", "01.2.3", "1.x.3", "1.2.3-", "-1.2.3"} {
		if v, err := Parse(in); !errors.Is(err, ErrInvalid) {
			t.Errorf("Parse(%q) = %v, %v; want an error wrapping ErrInvalid", in, v, err)
		}
	}
}
