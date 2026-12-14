package assert

import (
	"errors"
	"testing"
)

func TestAsString(t *testing.T) {
	tests := []struct {
		in     any
		want   string
		wantOK bool
	}{
		{"gopher", "gopher", true},
		{"", "", true},
		{42, "", false},
		{[]byte("bytes"), "", false},
		{nil, "", false},
	}
	for _, tt := range tests {
		got, ok := AsString(tt.in)
		if got != tt.want || ok != tt.wantOK {
			t.Errorf("AsString(%#v) = %q, %t; want %q, %t", tt.in, got, ok, tt.want, tt.wantOK)
		}
	}
}

type door struct {
	closed bool
	err    error
}

func (d *door) Close() error {
	d.closed = true
	return d.err
}

func TestCloseIfCloser(t *testing.T) {
	d := &door{}
	called, err := CloseIfCloser(d)
	if !called || err != nil || !d.closed {
		t.Errorf("CloseIfCloser(door) = %t, %v (closed=%t); want true, nil (closed=true)", called, err, d.closed)
	}

	stuck := errors.New("door is stuck")
	d = &door{err: stuck}
	if called, err := CloseIfCloser(d); !called || err != stuck {
		t.Errorf("CloseIfCloser(stuck door) = %t, %v; want true, %v", called, err, stuck)
	}

	if called, err := CloseIfCloser("not a door"); called || err != nil {
		t.Errorf("CloseIfCloser(string) = %t, %v; want false, nil", called, err)
	}
}
