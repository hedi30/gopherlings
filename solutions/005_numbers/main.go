// Go has lots of numeric types: int, int8 ... int64, uint, uint8 (alias:
// byte) ... uint64, float32, float64, plus complex64/128. Plain int is 64
// bits wide on every machine you are likely to use.
//
// Unlike C, Go NEVER converts between numeric types implicitly. Not even
// int -> int64, not even int -> float64. Mixing them is a compile error:
//
//	var n int = 3
//	var f float64 = 1.5
//	f * n           // error: mismatched types float64 and int
//	f * float64(n)  // ok: an explicit conversion, written T(x)
//
// (Rust folks: think `as`, but spelled like a function call.)
//
// Things to know:
//   - integer division truncates: 7 / 2 == 3. Convert first if you want 3.5.
//   - float -> int conversion truncates toward zero: int(2.9) == 2.
//   - fixed-size integers wrap around silently on overflow:
//     a uint8 holding 255, plus one, is 0. No panic - unlike Rust debug
//     builds or Zig's safety checks!
//
// Make the program compile and print a correct average.

package main

import "fmt"

func main() {
	total := 7
	count := 2
	avg := float64(total) / float64(count)
	fmt.Println("average:", avg)

	price := 2.5
	qty := 4
	fmt.Println("cost:", price*float64(qty))

	fmt.Println("whole:", int(avg))

	var b uint8 = 255
	b++
	fmt.Println("byte:", b)
}
