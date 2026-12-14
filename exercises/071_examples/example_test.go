package plural_test

import (
	"fmt"

	plural "gopherlings/exercises/071_examples"
)

func ExamplePlural() {
	fmt.Println(plural.Plural(1, "gopher"))
	fmt.Println(plural.Plural(3, "gopher"))
	fmt.Println(plural.Plural(2, "box"))
	fmt.Println(plural.Plural(0, "bus"))
	// Output:
	// 1 gopher
	// 3 gophers
	// 2 boxs
	// 0 buss
}

// TODO: write ExampleList.
