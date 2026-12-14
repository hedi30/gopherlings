package config

import (
	"errors"
	"strconv"
	"testing"
)

func TestPortOK(t *testing.T) {
	if n, err := Port(map[string]string{"PORT": "8080"}); n != 8080 || err != nil {
		t.Errorf("Port(8080) = %d, %v; want 8080, nil", n, err)
	}
}

func TestPortMessages(t *testing.T) {
	tests := []struct {
		env  map[string]string
		want string
	}{
		{map[string]string{}, "config: PORT not set"},
		{map[string]string{"PORT": "abc"}, `config: parsing PORT "abc": strconv.Atoi: parsing "abc": invalid syntax`},
		{map[string]string{"PORT": "70000"}, "config: PORT 70000 out of range 1-65535"},
	}
	for _, tt := range tests {
		_, err := Port(tt.env)
		if err == nil || err.Error() != tt.want {
			t.Errorf("Port(%v) error = %v\n want %s", tt.env, err, tt.want)
		}
	}
}

func TestPortWraps(t *testing.T) {
	_, err := Port(map[string]string{"PORT": "abc"})
	inner := errors.Unwrap(err)
	if _, ok := inner.(*strconv.NumError); !ok {
		t.Fatalf("errors.Unwrap(err) = %v (%T), want the *strconv.NumError from Atoi - did you use %%w?", inner, inner)
	}
	if !errors.Is(err, strconv.ErrSyntax) {
		t.Errorf("errors.Is(err, strconv.ErrSyntax) = false, want true")
	}
}
