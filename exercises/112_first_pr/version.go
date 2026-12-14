package semver

import (
	"fmt"
	"strings"
)

// Separators used in the textual form MAJOR.MINOR.PATCH-PRE+BUILD.
const (
	preSep   = "-" // starts the pre-release part: 1.0.0-rc.1
	buildSep = "+" // starts the build metadata: 1.0.0+sha.5114f85
	identSep = "." // separates identifiers: rc.1, sha.5114f85
)

// Version is a parsed semantic version.
type Version struct {
	Major, Minor, Patch int

	// Pre holds the pre-release identifiers, e.g. ["rc", "1"] for
	// 1.0.0-rc.1. It is empty for a normal release.
	Pre []string

	// Build is the build metadata without the leading "+". It is ignored
	// when comparing versions.
	Build string
}

// IsPrerelease reports whether v has a pre-release part.
func (v Version) IsPrerelease() bool {
	return len(v.Pre) > 0
}

// String returns v in canonical form, without a leading "v".
func (v Version) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d.%d.%d", v.Major, v.Minor, v.Patch)
	if v.IsPrerelease() {
		b.WriteString(preSep + strings.Join(v.Pre, identSep))
	}
	if v.Build != "" {
		b.WriteString(buildSep + v.Build)
	}
	return b.String()
}
