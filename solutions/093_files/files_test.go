package files

import (
	"os"
	"path/filepath"
	"testing"
)

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(data)
}

func TestWriteLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.txt")
	if err := WriteLines(path, []string{"one", "two", "three"}); err != nil {
		t.Fatalf("WriteLines: %v", err)
	}
	if got, want := readFile(t, path), "one\ntwo\nthree\n"; got != want {
		t.Errorf("file contains %q, want %q (did everything get flushed?)", got, want)
	}

	// Writing again must replace the old content, not add to it.
	if err := WriteLines(path, []string{"fresh"}); err != nil {
		t.Fatalf("WriteLines: %v", err)
	}
	if got, want := readFile(t, path), "fresh\n"; got != want {
		t.Errorf("after rewriting, file contains %q, want %q", got, want)
	}
}

func TestAppendLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log.txt")
	if err := os.WriteFile(path, []byte("a\nb\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := AppendLine(path, "c"); err != nil {
		t.Fatalf("AppendLine: %v", err)
	}
	if got, want := readFile(t, path), "a\nb\nc\n"; got != want {
		t.Errorf("after AppendLine(%q), file contains %q, want %q", "c", got, want)
	}

	fresh := filepath.Join(t.TempDir(), "new.txt")
	if err := AppendLine(fresh, "first"); err != nil {
		t.Fatalf("AppendLine on a missing file: %v (it should create the file)", err)
	}
	if got, want := readFile(t, fresh), "first\n"; got != want {
		t.Errorf("new file contains %q, want %q", got, want)
	}
}

func TestCountLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "three.txt")
	if err := os.WriteFile(path, []byte("x\ny\nz\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if n, err := CountLines(path); n != 3 || err != nil {
		t.Errorf("CountLines(three lines) = %d, %v; want 3, nil", n, err)
	}

	if n, err := CountLines(filepath.Join(dir, "missing.txt")); n != 0 || err != nil {
		t.Errorf("CountLines(missing file) = %d, %v; want 0, nil", n, err)
	}

	// A directory cannot be read as a file: that is a real error.
	if _, err := CountLines(dir); err == nil {
		t.Errorf("CountLines(a directory) returned a nil error, want an error")
	}
}
