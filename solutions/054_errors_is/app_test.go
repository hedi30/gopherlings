package app

import (
	"errors"
	"fmt"
	"testing"
)

func TestLoadProfile(t *testing.T) {
	if p, err := LoadProfile(1, 1); p != "profile of ada" || err != nil {
		t.Errorf("LoadProfile(1, 1) = %q, %v; want \"profile of ada\", nil", p, err)
	}
	_, err := LoadProfile(99, 1)
	if err == nil || err.Error() != "load profile: user 99: not found" {
		t.Errorf("LoadProfile(99, 1) error = %v, want \"load profile: user 99: not found\"", err)
	}
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("errors.Is(LoadProfile(99, 1), ErrNotFound) = false; some layer broke the chain")
	}
}

func TestStatusCode(t *testing.T) {
	_, notFound := LoadProfile(99, 1)
	_, forbidden := LoadProfile(2, 1)
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"nil", nil, 200},
		{"bare sentinel", ErrNotFound, 404},
		{"LoadProfile(99, 1)", notFound, 404},
		{"LoadProfile(2, 1)", forbidden, 403},
		{"double-wrapped forbidden", fmt.Errorf("handler: %w", fmt.Errorf("auth: %w", ErrForbidden)), 403},
		{"unrelated", errors.New("database is down"), 500},
		{"look-alike text", errors.New("not found"), 500},
	}
	for _, tt := range tests {
		if got := StatusCode(tt.err); got != tt.want {
			t.Errorf("StatusCode(%s: %v) = %d, want %d", tt.name, tt.err, got, tt.want)
		}
	}
}
