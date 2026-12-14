package form

import (
	"errors"
	"fmt"
	"testing"
)

func TestParseAge(t *testing.T) {
	if n, err := ParseAge("36"); n != 36 || err != nil {
		t.Errorf("ParseAge(36) = %d, %v; want 36, nil", n, err)
	}
	tests := map[string]string{
		"x":  "parse age: age: not a number",
		"-1": "parse age: age: negative",
	}
	for in, want := range tests {
		_, err := ParseAge(in)
		if err == nil || err.Error() != want {
			t.Errorf("ParseAge(%q) error = %v, want %q", in, err, want)
		}
	}
}

func TestBadField(t *testing.T) {
	_, err := ParseAge("x")
	if f, ok := BadField(err); f != "age" || !ok {
		t.Errorf("BadField(ParseAge error) = %q, %t; want \"age\", true", f, ok)
	}
	wrapped := fmt.Errorf("handle signup: %w", err)
	if f, ok := BadField(wrapped); f != "age" || !ok {
		t.Errorf("BadField(wrapped twice) = %q, %t; want \"age\", true", f, ok)
	}
	direct := &FieldError{Field: "email", Msg: "missing @"}
	if f, ok := BadField(direct); f != "email" || !ok {
		t.Errorf("BadField(*FieldError) = %q, %t; want \"email\", true", f, ok)
	}
	if f, ok := BadField(errors.New("age: nope")); ok {
		t.Errorf("BadField(plain error) = %q, true; want \"\", false", f)
	}
	if _, ok := BadField(nil); ok {
		t.Errorf("BadField(nil) = true, want false")
	}
}
