package safe

import (
	"strings"
	"testing"
)

func TestSafeDiv(t *testing.T) {
	if q, err := SafeDiv(7, 2); q != 3 || err != nil {
		t.Errorf("SafeDiv(7, 2) = %d, %v; want 3, nil", q, err)
	}
	q, err := SafeDiv(1, 0)
	if err == nil {
		t.Fatalf("SafeDiv(1, 0) returned no error")
	}
	if q != 0 || !strings.Contains(err.Error(), "integer divide by zero") {
		t.Errorf("SafeDiv(1, 0) = %d, %q; want 0 and an error mentioning \"integer divide by zero\"", q, err)
	}
}

func panics(f func()) (did bool) {
	defer func() { did = recover() != nil }()
	f()
	return false
}

func TestMustAtoi(t *testing.T) {
	if got := MustAtoi("123"); got != 123 {
		t.Errorf("MustAtoi(\"123\") = %d, want 123", got)
	}
	if !panics(func() { MustAtoi("12x") }) {
		t.Errorf("MustAtoi(\"12x\") did not panic")
	}
}
