// Functions are declared with func. Parameter types come AFTER the names,
// and the return type comes after the parameter list:
//
//	func add(a int, b int) int { return a + b }
//	func add(a, b int) int     { return a + b }   // same thing, shorter
//
// This exercise is not a program: it is a package with tests. Look at
// functions_test.go to see what is expected - the tests are the spec.
// Do not change the test file; fix this one.

package functions

// Double returns n times two.
func Double(n int) int {
	return n * 2
}

// Greet returns "Hello, <name>!".
func Greet(name string) string {
	return "Hello, " + name + "!"
}
