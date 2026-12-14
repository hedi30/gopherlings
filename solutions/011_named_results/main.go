// Results can have names, just like parameters:
//
//	func split(sum int) (x, y int) {
//		x = sum * 4 / 9
//		y = sum - x
//		return // a "naked" return: returns the current x and y
//	}
//
// Named results are ordinary local variables that start at their zero
// value. They also DOCUMENT what each result means, which helps a lot when
// two results share a type: (width, height int) says more than (int, int).
//
// Because they are already declared, you assign them with =, not :=.
// Writing `x := 0` in the function body is an error: x already exists in
// that scope.
//
// Style note from real code bases: naming results for documentation is
// great, but keep naked returns for short functions; in a long function a
// bare `return` makes the reader scroll up to see what is returned.
//
// Make the program compile and print the expected output.

package main

import "fmt"

// rectangle returns the area and the perimeter of a w-by-h rectangle.
func rectangle(w, h float64) (area, perimeter float64) {
	area = w * h
	perimeter = 2 * (w + h)
	return
}

// countVowels counts the vowels (a, e, i, o, u) and the other bytes in s.
func countVowels(s string) (vowels, others int) {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case 'a', 'e', 'i', 'o', 'u':
			vowels++
		default:
			others++
		}
	}
	return vowels, others
}

func main() {
	a, p := rectangle(3, 4)
	fmt.Println("area:", a, "perimeter:", p)

	v, o := countVowels("golang")
	fmt.Println("vowels:", v, "others:", o)
}
