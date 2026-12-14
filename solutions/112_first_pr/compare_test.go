package semver

import (
	"slices"
	"testing"
)

// Precedence examples from the SemVer 2.0.0 specification, in order.
var specOrder = []string{
	"1.0.0-alpha",
	"1.0.0-alpha.1",
	"1.0.0-alpha.beta",
	"1.0.0-beta",
	"1.0.0-beta.2",
	"1.0.0-rc.1",
	"1.0.0",
	"1.9.0",
	"1.10.0",
	"2.0.0",
}

func TestCompareSpecOrder(t *testing.T) {
	for i := 0; i+1 < len(specOrder); i++ {
		a, b := MustParse(specOrder[i]), MustParse(specOrder[i+1])
		if Compare(a, b) != -1 || Compare(b, a) != +1 {
			t.Errorf("want %s < %s, got Compare = %d", a, b, Compare(a, b))
		}
	}
}

func TestCompareIgnoresBuild(t *testing.T) {
	if c := Compare(MustParse("1.0.0+a"), MustParse("1.0.0+b")); c != 0 {
		t.Errorf("Compare(1.0.0+a, 1.0.0+b) = %d, want 0", c)
	}
}

func TestComparePreIdentifiers(t *testing.T) {
	cases := []struct {
		a, b []string
		want int
	}{
		{[]string{"rc", "9"}, []string{"rc", "10"}, -1},
		{[]string{"1"}, []string{"alpha"}, -1},
		{[]string{"alpha"}, []string{"alpha", "1"}, -1},
		{[]string{"beta", "11"}, []string{"beta", "2"}, +1},
		{nil, []string{"rc", "1"}, +1},
	}
	for _, c := range cases {
		a := Version{Major: 1, Pre: c.a}
		b := Version{Major: 1, Pre: c.b}
		if got := Compare(a, b); got != c.want {
			t.Errorf("Compare(%s, %s) = %d, want %d", a, b, got, c.want)
		}
	}
}

func TestSort(t *testing.T) {
	vs := make([]Version, len(specOrder))
	for i, s := range specOrder {
		vs[len(vs)-1-i] = MustParse(s) // reversed
	}
	Sort(vs)
	got := make([]string, len(vs))
	for i, v := range vs {
		got[i] = v.String()
	}
	if !slices.Equal(got, specOrder) {
		t.Errorf("Sort =\n%v\nwant\n%v", got, specOrder)
	}
}

func TestLatest(t *testing.T) {
	vs := []Version{MustParse("1.2.0"), MustParse("1.10.0"), MustParse("2.0.0-beta"), MustParse("1.9.9")}
	if v, ok := Latest(vs, false); !ok || v.String() != "1.10.0" {
		t.Errorf("Latest(stable only) = %s, %v; want 1.10.0, true", v, ok)
	}
	if v, ok := Latest(vs, true); !ok || v.String() != "2.0.0-beta" {
		t.Errorf("Latest(with pre-releases) = %s, %v; want 2.0.0-beta, true", v, ok)
	}
	if _, ok := Latest(nil, true); ok {
		t.Errorf("Latest(nil) reported ok = true")
	}
}
