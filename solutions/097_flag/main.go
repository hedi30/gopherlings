// Command-line flags come from package flag (std's tiny cousin of clap):
//
//	name := flag.String("name", "world", "who to greet")  // returns *string!
//	n := flag.Int("n", 1, "repeat count")                 // returns *int
//	flag.Parse()                                          // fills them in
//	fmt.Println(*name, *n)                                // dereference
//	flag.Args()                                           // leftover positional args
//
// Until flag.Parse() runs, every flag still holds its default value.
// Users may write -name=x, -name x, or --name x. Bool flags are just -shout
// (or -shout=false). Parsing stops at the first non-flag argument, so flags
// go before positional arguments. You get -h / -help for free.
//
// Bigger CLIs with subcommands (`git commit -m`) use one flag.FlagSet per
// subcommand; that is also how you test flag parsing without touching the
// global state.
//
// The runner starts this program as:
//
//	go run ./exercises/097_flag -name Gopher -times 2 -shout pizza tacos
//
// Make it compile and use the flags.

package main

import (
	"flag"
	"fmt"
	"strings"
)

func main() {
	name := flag.String("name", "world", "who to greet")
	times := flag.Int("times", 1, "how many times to greet")
	shout := flag.Bool("shout", false, "SHOUT the greeting")
	flag.Parse()

	greeting := "Hello, " + *name + "!"
	if *shout {
		greeting = strings.ToUpper(greeting)
	}
	for range *times {
		fmt.Println(greeting)
	}
	fmt.Println("leftover args:", flag.Args())
}
