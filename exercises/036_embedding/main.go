// Go has no inheritance. It has COMPOSITION, with a little sugar called
// EMBEDDING: put a type in a struct without a field name.
//
//	type Animal struct{ Name string }
//	func (a Animal) Describe() string { ... }
//
//	type Dog struct {
//		Animal        // embedded: the field is called Animal
//		Breed string
//	}
//
// The fields and methods of the embedded Animal are PROMOTED, so d.Name
// and d.Describe() work, as shorthands for d.Animal.Name and
// d.Animal.Describe(). If Dog declares its own Describe, the outer one
// wins (it shadows the promoted method). It can still call d.Animal.Describe().
//
// But a Dog is NOT an Animal. You cannot pass a Dog where an Animal is
// expected, because there is no subtyping. Pass the embedded field instead:
// d.Animal. (Interfaces, the next chapter, are how Go does polymorphism.)
//
// Rust has nothing quite like this. The closest thing is implementing Deref.
//
// Make Dog embed Animal, and fix the call to greet.

package main

import "fmt"

// Animal is anything with a name.
type Animal struct {
	Name string
}

// Describe introduces the animal.
func (a Animal) Describe() string {
	return "I am " + a.Name
}

// Dog is an Animal with a breed... by composition.
type Dog struct {
	animal Animal
	Breed  string
}

// Describe shadows the promoted Animal.Describe.
func (d Dog) Describe() string {
	return d.Animal.Describe() + ", a " + d.Breed
}

// Speak uses the promoted field Name.
func (d Dog) Speak() string {
	return d.Name + " says woof"
}

func greet(a Animal) {
	fmt.Println("Hello,", a.Name)
}

func main() {
	d := Dog{animal: Animal{Name: "Rex"}, Breed: "beagle"}

	fmt.Println(d.Name)
	fmt.Println(d.Animal.Describe())
	fmt.Println(d.Describe())
	fmt.Println(d.Speak())
	greet(d)
}
