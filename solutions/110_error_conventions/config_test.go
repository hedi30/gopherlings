package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// checkStyle enforces the Go conventions for error strings.
func checkStyle(t *testing.T, err error) {
	t.Helper()
	msg := err.Error()
	if r, _ := utf8.DecodeRuneInString(msg); unicode.IsUpper(r) {
		t.Errorf("error %q starts with a capital letter", msg)
	}
	if strings.HasSuffix(msg, ".") || strings.HasSuffix(msg, "!") || strings.HasSuffix(msg, "\n") {
		t.Errorf("error %q ends with punctuation or a newline", msg)
	}
	if strings.Contains(strings.ToLower(msg), "error:") {
		t.Errorf("error %q contains a redundant %q", msg, "error:")
	}
}

func TestSentinelStyle(t *testing.T) {
	checkStyle(t, ErrInvalidPort)
}

func TestParsePort(t *testing.T) {
	for _, s := range []string{"1", "443", "65535"} {
		if _, err := ParsePort(s); err != nil {
			t.Errorf("ParsePort(%q): unexpected error %v", s, err)
		}
	}
	for _, s := range []string{"abc", "0", "70000", ""} {
		_, err := ParsePort(s)
		if err == nil {
			t.Errorf("ParsePort(%q): want an error, got nil", s)
			continue
		}
		checkStyle(t, err)
		if !errors.Is(err, ErrInvalidPort) {
			t.Errorf("ParsePort(%q): errors.Is(err, ErrInvalidPort) is false for %q", s, err)
		}
		if !strings.Contains(err.Error(), `"`+s+`"`) {
			t.Errorf("ParsePort(%q): error %q does not mention the input (quoted with %%q)", s, err)
		}
	}
}

func TestLoadPortMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nope.txt")
	_, err := LoadPort(path)
	if err == nil {
		t.Fatal("LoadPort(missing file): want an error, got nil")
	}
	checkStyle(t, err)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("LoadPort(missing file): errors.Is(err, fs.ErrNotExist) is false for %q (wrap with %%w)", err)
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("LoadPort(missing file): error %q does not mention the path", err)
	}
}

func TestLoadPortBadContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "port.txt")
	if err := os.WriteFile(path, []byte("eighty\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := LoadPort(path)
	if err == nil {
		t.Fatal("LoadPort(bad content): want an error, got nil")
	}
	checkStyle(t, err)
	if !errors.Is(err, ErrInvalidPort) {
		t.Errorf("LoadPort(bad content): errors.Is(err, ErrInvalidPort) is false for %q", err)
	}
	if !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), `"eighty"`) {
		t.Errorf("LoadPort(bad content): error %q should mention both the path and the bad value", err)
	}
}

func TestLoadPortOK(t *testing.T) {
	path := filepath.Join(t.TempDir(), "port.txt")
	if err := os.WriteFile(path, []byte("  8080\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if port, err := LoadPort(path); port != 8080 || err != nil {
		t.Errorf("LoadPort = %d, %v; want 8080, nil", port, err)
	}
}
