// Go's if needs no parentheses, but the braces are mandatory:
//
//	if x > 10 {
//		...
//	} else if x > 5 {
//		...
//	}
//
// An if can start with a short statement. Variables declared there live
// only inside the if / else-if / else chain:
//
//	if n := len(name); n > 10 {
//		return "long"
//	}
//	// n does not exist here
//
// Idiomatic Go avoids deep else-nesting. Handle the special and error
// cases FIRST and return early, so the "happy path" stays at the left edge:
//
//	if bad {
//		return ...
//	}
//	if otherBad {
//		return ...
//	}
//	// happy path, not indented
//
// You'll see this shape everywhere as `if err != nil { return err }`.
//
// CheckUsername below is a nested pyramid AND it has a bug. Rewrite it in
// the early-return style; the bug becomes much easier to see.

package username

// CheckUsername returns "" if name is a valid username, or the reason why
// it is not. The rules are checked in this order:
//   - "empty" if name is ""
//   - "too short" if it is shorter than 3 bytes
//   - "too long" if it is longer than 12 bytes
//   - "must start with a letter" if the first byte is not in 'a'..'z'
//
// (name[0] is the first BYTE of the string; strings get their own
// exercises in the next chapter.)
func CheckUsername(name string) string {
	result := ""
	if name != "" {
		if len(name) >= 3 {
			if len(name) < 12 {
				if name[0] >= 'a' && name[0] <= 'z' {
					result = ""
				} else {
					result = "must start with a letter"
				}
			} else {
				result = "too long"
			}
		} else {
			result = "too short"
		}
	} else {
		result = "empty"
	}
	return result
}
