package inventory

import (
	"maps"
	"slices"
	"testing"
)

func TestHasRole(t *testing.T) {
	roles := []string{"reader", "writer", "admin"}
	for _, r := range roles {
		if !HasRole(roles, r) {
			t.Errorf("HasRole(%q, %q) = false, want true", roles, r)
		}
	}
	if HasRole(roles, "root") {
		t.Errorf("HasRole(%q, \"root\") = true, want false", roles)
	}
	if HasRole(nil, "admin") {
		t.Error("HasRole(nil, \"admin\") = true, want false")
	}
}

func TestUnique(t *testing.T) {
	in := []int{3, 1, 3, 2, 1, 3}
	got := Unique(in)
	if want := []int{1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("Unique([3 1 3 2 1 3]) = %v, want %v", got, want)
	}
	if want := []int{3, 1, 3, 2, 1, 3}; !slices.Equal(in, want) {
		t.Errorf("Unique modified its input: it is now %v, was %v", in, want)
	}
}

func TestSortedKeys(t *testing.T) {
	m := map[string]int{}
	letters := "qwertyuiopasdfghjklzxcvbnm"
	for i, r := range letters {
		m[string(r)] = i
	}
	got := SortedKeys(m)
	want := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m",
		"n", "o", "p", "q", "r", "s", "t", "u", "v", "w", "x", "y", "z"}
	if !slices.Equal(got, want) {
		t.Errorf("SortedKeys = %v,\nwant %v", got, want)
	}
}

func TestByPosition(t *testing.T) {
	got := ByPosition([]string{"ann", "bob", "cy"})
	want := map[int]string{0: "ann", 1: "bob", 2: "cy"}
	if !maps.Equal(got, want) {
		t.Errorf("ByPosition([ann bob cy]) = %v, want %v", got, want)
	}
}
