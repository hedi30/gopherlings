// Structs are COMPARABLE with == when all their fields are comparable.
// Two struct values are equal when every field is equal:
//
//	Point{1, 2} == Point{1, 2} // true
//
// A comparable struct can be a MAP KEY, which is very handy for grids,
// composite keys and caches:
//
//	seen := map[Point]bool{}
//	seen[Point{1, 2}] = true
//
// (Rust needs #[derive(PartialEq, Eq, Hash)] for this. In Go you get it
// for free, as long as the fields allow it.)
//
// What is NOT comparable: slices, maps and functions. A single such field
// makes the whole struct non-comparable, so == and map keys stop compiling.
// ARRAYS are comparable, because their length is part of the type.
//
// The robot below walks a grid and remembers every square it visited. But
// someone stored the coordinates in a slice... Make Pos comparable again,
// without changing the idea of "Coords holds x and y".

package main

import "fmt"

// Pos is a square on the grid: Coords[0] is x, Coords[1] is y.
type Pos struct {
	Coords [2]int
}

func step(p Pos, move rune) Pos {
	x, y := p.Coords[0], p.Coords[1]
	switch move {
	case 'U':
		y++
	case 'D':
		y--
	case 'L':
		x--
	case 'R':
		x++
	}
	return Pos{Coords: [2]int{x, y}}
}

func main() {
	start := Pos{Coords: [2]int{0, 0}}
	visited := map[Pos]bool{start: true}

	p := start
	for _, m := range "RRUULLDDRU" {
		p = step(p, m)
		visited[p] = true
	}

	fmt.Println("squares visited:", len(visited))
	fmt.Println("back at start:", p == start)
	fmt.Println("final position:", p.Coords)
}
