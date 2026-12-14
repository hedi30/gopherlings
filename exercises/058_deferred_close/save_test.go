package save

import (
	"errors"
	"strings"
	"testing"
)

var (
	errDiskFull = errors.New("disk full")
	errFlush    = errors.New("flush failed")
)

// fakeFile records writes. It can fail on the Nth write or on Close.
type fakeFile struct {
	buf         strings.Builder
	failWriteAt int // 1-based; 0 = never fail
	writes      int
	closeErr    error
	closed      int
}

func (f *fakeFile) Write(p []byte) (int, error) {
	f.writes++
	if f.writes == f.failWriteAt {
		return 0, errDiskFull
	}
	return f.buf.Write(p)
}

func (f *fakeFile) String() string { return f.buf.String() }

func (f *fakeFile) Close() error {
	f.closed++
	return f.closeErr
}

func TestSaveOK(t *testing.T) {
	f := &fakeFile{}
	if err := Save(f, []string{"a", "b"}); err != nil {
		t.Fatalf("Save = %v, want nil", err)
	}
	if got := f.String(); got != "a\nb\n" {
		t.Errorf("wrote %q, want %q", got, "a\nb\n")
	}
	if f.closed != 1 {
		t.Errorf("Close called %d times, want 1", f.closed)
	}
}

func TestSaveCloseFails(t *testing.T) {
	f := &fakeFile{closeErr: errFlush}
	err := Save(f, []string{"a"})
	if !errors.Is(err, errFlush) {
		t.Errorf("Save = %v, want the error from Close (%v)", err, errFlush)
	}
}

func TestSaveWriteFails(t *testing.T) {
	f := &fakeFile{failWriteAt: 2, closeErr: errFlush}
	err := Save(f, []string{"a", "b", "c"})
	if !errors.Is(err, errDiskFull) {
		t.Errorf("Save = %v, want the first write error (%v) to be reported", err, errDiskFull)
	}
	if f.closed != 1 {
		t.Errorf("Close called %d times after a failed write, want 1", f.closed)
	}
}
