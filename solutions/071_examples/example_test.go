package plural_test

import (
	"fmt"

	plural "gopherlings/solutions/071_examples"
)

func ExamplePlural() {
	fmt.Println(plural.Plural(1, "gopher"))
	fmt.Println(plural.Plural(3, "gopher"))
	fmt.Println(plural.Plural(2, "box"))
	fmt.Println(plural.Plural(0, "bus"))
	// Output:
	// 1 gopher
	// 3 gophers
	// 2 boxes
	// 0 buses
}

func ExampleList() {
	fmt.Println(plural.List([]string{"Go"}))
	fmt.Println(plural.List([]string{"Rust", "Zig"}))
	fmt.Println(plural.List([]string{"Go", "Rust", "Zig"}))
	// Output:
	// Go
	// Rust and Zig
	// Go, Rust and Zig
}
