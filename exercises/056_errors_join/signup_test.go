package signup

import (
	"errors"
	"testing"
)

func TestValid(t *testing.T) {
	if err := Validate(Form{Name: "ada", Email: "ada@example.com", Age: 36}); err != nil {
		t.Errorf("Validate(valid form) = %v, want nil", err)
	}
}

func TestAllProblems(t *testing.T) {
	err := Validate(Form{Age: 9})
	for _, want := range []error{ErrNoName, ErrBadEmail, ErrTooYoung} {
		if !errors.Is(err, want) {
			t.Errorf("errors.Is(err, %q) = false, want true (err = %q)", want, err)
		}
	}
	want := "name is required\nemail must contain @\nmust be at least 13"
	if err == nil || err.Error() != want {
		t.Errorf("Validate(empty form).Error() = %q, want %q", err, want)
	}
}

func TestSomeProblems(t *testing.T) {
	err := Validate(Form{Name: "bob", Email: "bob", Age: 12})
	if !errors.Is(err, ErrBadEmail) || !errors.Is(err, ErrTooYoung) {
		t.Errorf("Validate(bad email, too young) = %q, want both ErrBadEmail and ErrTooYoung", err)
	}
	if errors.Is(err, ErrNoName) {
		t.Errorf("Validate(name=bob) reports ErrNoName, but the name is fine")
	}
}
