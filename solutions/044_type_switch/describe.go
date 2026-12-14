// A chain of comma-ok assertions gets old fast. A TYPE SWITCH is the tidy
// version (a bit like Rust `match` on an enum, except the set of types is
// open):
//
//	switch x := v.(type) {
//	case int:
//		// here x is an int
//	case string, []byte:
//		// several types in one case: x stays the interface type (any)
//	case nil:
//		// v is a nil interface
//	default:
//		// x is the interface type again
//	}
//
// Note the `x :=` part. Without it you can still switch on the type, but
// inside each case v keeps the interface type and you can't use it as an
// int.
//
// Cases are checked IN ORDER, and an interface case matches every type
// that satisfies it. If a type is both an error and a Stringer, whichever
// case comes first wins.
//
// The tests pin down the rules. Fix Describe.

package describe

import (
	"fmt"
	"strconv"
)

// Describe returns a short description of v:
//
//	nil              -> "nil"
//	int 7            -> "int 7"
//	string "hi"      -> `string "hi"`
//	bool / float64   -> "bool true", "float64 1.5"
//	error            -> "error: <message>"     (errors win over Stringers)
//	fmt.Stringer     -> "stringer: <String()>"
//	anything else    -> "unknown <type>"        e.g. "unknown []int"
func Describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int:
		return "int " + strconv.Itoa(x)
	case string:
		return "string " + strconv.Quote(x)
	case bool, float64:
		return fmt.Sprintf("%T %v", x, x)
	case error:
		return "error: " + x.Error()
	case fmt.Stringer:
		return "stringer: " + x.String()
	default:
		return fmt.Sprintf("unknown %T", x)
	}
}
