// Sometimes you need a struct exactly once and giving it a name would be
// noise. Go lets you write the type inline - an "anonymous struct":
//
//	server := struct {
//		Host string
//		Port int
//	}{Host: "localhost", Port: 8080}
//
// The type is `struct{ Host string; Port int }` and the literal follows it
// immediately. You will see this most often in TABLE-DRIVEN TESTS, the
// house style of Go testing:
//
//	tests := []struct {
//		in   string
//		want int
//	}{
//		{"a", 1},       // inside the slice the element type is implied,
//		{in: "bb", want: 2}, // so each element is just {...}
//	}
//
// Below, `cases` is a table of words and their expected lengths, but its
// element type is an empty struct{} - it has no fields at all! Give the
// anonymous struct the fields that the loop uses.

package main

import "fmt"

func main() {
	config := struct {
		Name    string
		Verbose bool
	}{Name: "gopherlings", Verbose: true}
	fmt.Println(config.Name, config.Verbose)

	cases := []struct {
		// TODO: fields go here
	}{
		{"go", 2},
		{"gopher", 6},
		{word: "", want: 0},
	}

	for _, c := range cases {
		got := len(c.word)
		fmt.Printf("len(%q) = %d, want %d, ok=%t\n", c.word, got, c.want, got == c.want)
	}
}
