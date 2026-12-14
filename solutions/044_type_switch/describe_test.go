package describe

import (
	"errors"
	"testing"
)

type color int

func (c color) String() string { return [...]string{"red", "green"}[c] }

// both is an error AND a Stringer.
type both struct{}

func (both) Error() string  { return "boom" }
func (both) String() string { return "BOTH" }

func TestDescribe(t *testing.T) {
	tests := []struct {
		in   any
		want string
	}{
		{nil, "nil"},
		{7, "int 7"},
		{-12, "int -12"},
		{"hi", `string "hi"`},
		{true, "bool true"},
		{1.5, "float64 1.5"},
		{errors.New("disk full"), "error: disk full"},
		{color(1), "stringer: green"},
		{both{}, "error: boom"},
		{[]int{1}, "unknown []int"},
		{int64(3), "unknown int64"},
	}
	for _, tt := range tests {
		if got := Describe(tt.in); got != tt.want {
			t.Errorf("Describe(%#v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
