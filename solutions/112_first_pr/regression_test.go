package semver

import (
	"strings"
	"testing"
)

// regressionCases reproduces bugs reported by users. Each case lists some
// version strings and the one Latest(vs, true) must pick. Name every case
// after its issue, so future readers know why it exists.
var regressionCases = []struct {
	issue string
	in    []string
	want  string
}{
	{"#42 rc.10 sorts after rc.9", []string{"v1.9.3", "v2.0.0-rc.9", "v2.0.0-rc.10"}, "2.0.0-rc.10"},
	{"#42 numeric identifiers after a dot", []string{"1.0.0-beta.11", "1.0.0-beta.2", "1.0.0-alpha.100"}, "1.0.0-beta.11"},
}

func TestRegressions(t *testing.T) {
	if len(regressionCases) == 0 {
		t.Fatal("no regression cases yet: add one that reproduces issue #42 (see ISSUE.md)")
	}
	coversPre := false
	for _, c := range regressionCases {
		vs := make([]Version, len(c.in))
		for i, s := range c.in {
			vs[i] = MustParse(s)
		}
		if got, ok := Latest(vs, true); !ok || got.String() != c.want {
			t.Errorf("%s: Latest(%v, true) = %s, want %s", c.issue, c.in, got, c.want)
		}
		coversPre = coversPre || strings.Contains(c.want, "-")
	}
	if !coversPre {
		t.Error("issue #42 is about pre-releases, but no case expects a pre-release version")
	}
}
