// Constants are declared with const. They are computed at compile time and
// can never change afterwards:
//
//	const Pi = 3.14159
//	Pi = 3              // compile error: cannot assign to Pi
//
// Go has no enum keyword. Instead, inside a const ( ... ) block you get
// iota: it is 0 on the first line of the block and goes up by one on every
// line. A line with no "= ..." simply REPEATS the previous expression
// (with the new value of iota):
//
//	const (
//		Red   = iota // 0
//		Green        // 1   (same as Green = iota)
//		Blue         // 2
//	)
//
// You can skip a value with the blank identifier _, and iota works inside
// any constant expression, e.g. 1 << iota for bit flags.
//
// Untyped constants have arbitrary precision, so 1 << 40 is fine as a
// constant; it only has to fit once you store it in a variable.
//
// There are three problems below: a constant being modified, size units
// that are off (KB should be 1024, not 1), and days of the week that are
// all stuck on the same number.

package main

import "fmt"

const (
	_  = iota             // skip 0, we don't want a unit of size 1
	KB = 1 << (10 * iota) // iota == 1 here
	MB
	GB
)

const (
	Sunday = iota
	Monday
	Tuesday
)

const AppName = "gopherlings"

func main() {
	fmt.Println("app:", AppName)
	fmt.Println("KB:", KB, "MB:", MB, "GB:", GB)
	fmt.Println("Tuesday is day", Tuesday)
}
