// Package greet is a tiny helper package for exercise 015.
//
// In Go, visibility is decided by the FIRST LETTER of a name:
//   - Upper case (Hello, MaxLen, Config): exported, usable from other packages
//   - lower case (hello, maxLen, config): unexported, private to this package
//
// That is the whole system: no pub, no private, no export lists. It applies
// to functions, types, constants, variables, struct fields and methods.
//
// Convention: every exported name gets a doc comment that starts with the
// name itself ("Hello returns ..."). go doc and pkg.go.dev show these.
package greet

import "strings"

// prefix is unexported: only code inside package greet can use it.
const prefix = "Hello, "

// hello returns a loud greeting for name.
func hello(name string) string {
	return prefix + shout(name) + "!"
}

func shout(s string) string {
	return strings.ToUpper(s)
}
