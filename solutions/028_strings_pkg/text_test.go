package text

import (
	"slices"
	"testing"
)

func TestSlug(t *testing.T) {
	tests := []struct{ in, want string }{
		{"Hello World", "hello-world"},
		{"  Learning   Go\tFAST ", "learning-go-fast"},
		{"one", "one"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := Slug(tt.in); got != tt.want {
			t.Errorf("Slug(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestParseTags(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{"go,rust", []string{"go", "rust"}},
		{" Go, rust ,ZIG,, ", []string{"go", "rust", "zig"}},
		{"", nil},
		{" , ,", nil},
	}
	for _, tt := range tests {
		if got := ParseTags(tt.in); !slices.Equal(got, tt.want) {
			t.Errorf("ParseTags(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestIsShouting(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"HEY!", true},
		{"STOP IT 123", true},
		{"ÉCOLE", true},
		{"Hey!", false},
		{"hello", false},
		{"123", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := IsShouting(tt.in); got != tt.want {
			t.Errorf("IsShouting(%q) = %t, want %t", tt.in, got, tt.want)
		}
	}
}

func TestCensor(t *testing.T) {
	tests := []struct{ s, word, want string }{
		{"darn it, darn", "darn", "**** it, ****"},
		{"oh heck", "heck", "oh ****"},
		{"all clean", "darn", "all clean"},
	}
	for _, tt := range tests {
		if got := Censor(tt.s, tt.word); got != tt.want {
			t.Errorf("Censor(%q, %q) = %q, want %q", tt.s, tt.word, got, tt.want)
		}
	}
}
