package username

import "testing"

func TestCheckUsername(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"", "empty"},
		{"ab", "too short"},
		{"abc", ""},
		{"gopher99", ""},
		{"abcdefghijkl", ""}, // exactly 12 bytes is fine
		{"abcdefghijklm", "too long"},
		{"1gopher", "must start with a letter"},
		{"Gopher", "must start with a letter"},
		{"_go", "must start with a letter"},
		{"zed", ""},
	}
	for _, tt := range tests {
		if got := CheckUsername(tt.name); got != tt.want {
			t.Errorf("CheckUsername(%q) = %q, want %q", tt.name, got, tt.want)
		}
	}
}
