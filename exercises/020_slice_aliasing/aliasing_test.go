package aliasing

import (
	"slices"
	"testing"
)

func TestWithItemIndependent(t *testing.T) {
	base := make([]string, 2, 10) // spare capacity on purpose
	base[0], base[1] = "a", "b"

	x := WithItem(base, "x")
	y := WithItem(base, "y")

	if want := []string{"a", "b", "x"}; !slices.Equal(x, want) {
		t.Errorf("first result changed after second call: got %q, want %q", x, want)
	}
	if want := []string{"a", "b", "y"}; !slices.Equal(y, want) {
		t.Errorf("WithItem(base, \"y\") = %q, want %q", y, want)
	}
	if spare := base[:3][2]; spare != "" {
		t.Errorf("WithItem wrote %q into base's backing array", spare)
	}
}

func TestWithItemNil(t *testing.T) {
	if got := WithItem(nil, "z"); !slices.Equal(got, []string{"z"}) {
		t.Errorf("WithItem(nil, \"z\") = %q, want [z]", got)
	}
}

func TestWithout(t *testing.T) {
	list := []string{"a", "b", "c", "d"}
	got := Without(list, 1)
	if want := []string{"a", "c", "d"}; !slices.Equal(got, want) {
		t.Errorf("Without([a b c d], 1) = %q, want %q", got, want)
	}
	if want := []string{"a", "b", "c", "d"}; !slices.Equal(list, want) {
		t.Errorf("Without modified its input: list is now %q, want %q", list, want)
	}
	if got := Without(list, 3); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("Without([a b c d], 3) = %q, want [a b c]", got)
	}
}
