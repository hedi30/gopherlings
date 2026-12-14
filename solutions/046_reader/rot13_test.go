package rot13

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

const (
	secret = "Lbh penpxrq gur pbqr! Tb tbcuref."
	plain  = "You cracked the code! Go gophers."
)

func TestReadAll(t *testing.T) {
	got, err := io.ReadAll(NewReader(strings.NewReader(secret)))
	if err != nil {
		t.Fatalf("io.ReadAll returned error %v", err)
	}
	if string(got) != plain {
		t.Errorf("read %q, want %q", got, plain)
	}
}

func TestContract(t *testing.T) {
	// iotest.TestReader exercises a reader with many different buffer
	// sizes. OneByteReader makes the wrapped reader return 1 byte per Read.
	r := NewReader(iotest.OneByteReader(strings.NewReader(secret)))
	if err := iotest.TestReader(r, []byte(plain)); err != nil {
		t.Error(err)
	}
}

func TestOnlyTouchesWhatWasRead(t *testing.T) {
	p := bytes.Repeat([]byte("a"), 8)
	n, _ := NewReader(strings.NewReader("Tb")).Read(p)
	if n != 2 || string(p) != "Goaaaaaa" {
		t.Errorf("Read into 8-byte buffer: n=%d, buffer=%q; want n=2, buffer=%q (bytes past n must be left alone)", n, p, "Goaaaaaa")
	}
}

func TestPassesErrorsThrough(t *testing.T) {
	boom := errors.New("boom")
	_, err := NewReader(iotest.ErrReader(boom)).Read(make([]byte, 4))
	if err != boom {
		t.Errorf("Read returned error %v, want the wrapped reader's error %v", err, boom)
	}
}
