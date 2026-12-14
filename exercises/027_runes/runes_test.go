package runes

import (
	"testing"
	"unicode/utf8"
)

func TestReverse(t *testing.T) {
	tests := []struct{ in, want string }{
		{"", ""},
		{"gopher", "rehpog"},
		{"héllo, 世界", "界世 ,olléh"},
		{"ʕ◔ϖ◔ʔ", "ʔ◔ϖ◔ʕ"},
	}
	for _, tt := range tests {
		got := Reverse(tt.in)
		if got != tt.want {
			t.Errorf("Reverse(%q) = %q, want %q", tt.in, got, tt.want)
		}
		if !utf8.ValidString(got) {
			t.Errorf("Reverse(%q) produced invalid UTF-8", tt.in)
		}
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		in   string
		n    int
		want string
	}{
		{"gopher", 3, "gop"},
		{"héllo, 世界", 2, "hé"},
		{"héllo, 世界", 8, "héllo, 世"},
		{"héllo, 世界", 9, "héllo, 世界"},
		{"abc", 10, "abc"},
		{"abc", 0, ""},
	}
	for _, tt := range tests {
		if got := Truncate(tt.in, tt.n); got != tt.want {
			t.Errorf("Truncate(%q, %d) = %q, want %q", tt.in, tt.n, got, tt.want)
		}
	}
}
