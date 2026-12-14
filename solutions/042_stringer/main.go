// The most common interface in Go is probably fmt.Stringer:
//
//	type Stringer interface {
//		String() string
//	}
//
// When you print a value with fmt (Println, %v, %s), fmt checks whether
// the value has a String method and calls it if it does. This is Rust's
// Display, minus the `impl`.
//
// Two classic traps:
//
//  1. RECEIVER KIND. If String has a POINTER receiver, only *T satisfies
//     Stringer. Printing a plain T value then silently ignores your method.
//
//  2. INFINITE RECURSION. Inside String, fmt.Sprintf("%v", t) calls
//     t.String() again, which calls Sprintf, and so on until the stack
//     overflows. Convert to the underlying type first: float64(t).
//     `go vet` catches this one for you.
//
// Both traps are below. Fix them.

package main

import "fmt"

// IPAddr is an IPv4 address.
type IPAddr [4]byte

// String formats ip as dotted decimal: "127.0.0.1".
func (ip IPAddr) String() string {
	return fmt.Sprintf("%d.%d.%d.%d", ip[0], ip[1], ip[2], ip[3])
}

// Celsius is a temperature.
type Celsius float64

// String formats c like "21.5°C".
func (c Celsius) String() string {
	return fmt.Sprintf("%v°C", float64(c))
}

func main() {
	fmt.Println(IPAddr{127, 0, 0, 1})
	fmt.Printf("dns: %v\n", IPAddr{8, 8, 8, 8})
	fmt.Println(Celsius(21.5))
}
