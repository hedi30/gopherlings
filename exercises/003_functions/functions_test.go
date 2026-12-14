package functions

import "testing"

func TestDouble(t *testing.T) {
	for _, n := range []int{0, 1, 2, 21, -4} {
		if got := Double(n); got != n*2 {
			t.Errorf("Double(%d) = %d, want %d", n, got, n*2)
		}
	}
}

func TestGreet(t *testing.T) {
	if got := Greet("gopher"); got != "Hello, gopher!" {
		t.Errorf("Greet(%q) = %q, want %q", "gopher", got, "Hello, gopher!")
	}
}
