// A Go module is a tree of packages: one package per directory, and the
// import path is the module path from go.mod plus the directory:
//
//	module gopherlings                         (go.mod)
//	exercises/106_internal_packages/           package shortener
//	exercises/106_internal_packages/internal/base62/   package base62
//
//	import "gopherlings/exercises/106_internal_packages/internal/base62"
//
// There are no relative imports ("./internal/base62") in module mode, and
// a path without a dot in its first element is looked up in the standard
// library. Always spell out the full path.
//
// The `internal` directory is special: packages below it can only be
// imported by code rooted at internal's PARENT. So base62 is usable by this
// package, but nobody who imports our module can depend on it - we can
// change it freely. Real projects use this a lot (e.g. internal/ in the Go
// repo itself, Kubernetes, Hugo). Inside internal/, names still need a
// capital letter to be visible to the other package.
//
// Typical layouts you will meet in the wild:
//
//	cmd/toolname/main.go    one directory per binary
//	internal/...            private implementation packages
//	foo.go, foo_test.go     the public API at the module root
//
// Make this package compile and pass its tests. Do not move any files.

package shortener

import "gopherlings/solutions/106_internal_packages/internal/base62"

// Shortener hands out short codes for URLs.
type Shortener struct {
	next  uint64
	codes map[string]string // code -> URL
}

// New returns an empty Shortener. Codes start at 1000 so they are never
// shorter than two characters.
func New() *Shortener {
	return &Shortener{next: 1000, codes: map[string]string{}}
}

// Shorten stores url and returns its short code.
func (s *Shortener) Shorten(url string) string {
	code := base62.Encode(s.next)
	s.next++
	s.codes[code] = url
	return code
}

// Resolve returns the URL for a code, and whether the code is known.
func (s *Shortener) Resolve(code string) (string, bool) {
	url, ok := s.codes[code]
	return url, ok
}
