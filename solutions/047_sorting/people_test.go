package people

import (
	"slices"
	"sort"
	"testing"
)

func sample() []Person {
	return []Person{
		{"Rob", 68}, {"Ken", 81}, {"Russ", 40}, {"Ian", 40},
		{"Robert", 61}, {"Brad", 40}, {"Andrew", 61},
	}
}

func TestByAge(t *testing.T) {
	ps := sample()
	sort.Sort(ByAge(ps))
	if !sort.IsSorted(ByAge(ps)) {
		t.Errorf("after sort.Sort(ByAge(ps)), ps is not sorted by age: %v", ps)
	}
}

func TestSortByAgeThenName(t *testing.T) {
	ps := sample()
	SortByAgeThenName(ps)
	want := []Person{
		{"Brad", 40}, {"Ian", 40}, {"Russ", 40},
		{"Andrew", 61}, {"Robert", 61}, {"Rob", 68}, {"Ken", 81},
	}
	if !slices.Equal(ps, want) {
		t.Errorf("SortByAgeThenName:\n got  %v\n want %v", ps, want)
	}
}
