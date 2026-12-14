// Files live in package os. An *os.File is both an io.Reader and an io.Writer.
//
//	f, err := os.Create(path)      // create or TRUNCATE, open for writing
//	f, err := os.Open(path)        // open read-only
//	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
//	defer f.Close()                // right after the error check, every time
//
// For whole files there are one-liners: os.ReadFile(path) and
// os.WriteFile(path, data, 0o644).
//
// Three classic traps:
//   - bufio.Writer collects writes in memory. Forget w.Flush() and the tail
//     of your data never reaches the file (no error, just missing bytes).
//   - OpenFile does exactly what the flags say. Without os.O_APPEND, writes
//     start at offset 0 and overwrite what was there.
//   - "File does not exist" is often not an error for your program. Check it
//     with errors.Is(err, fs.ErrNotExist) - BEFORE the generic err != nil.
//
// files_test.go uses t.TempDir(): a fresh directory that is deleted after
// the test. Never write test files into the source tree.
//
// Fix the three functions below.

package files

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// WriteLines creates (or truncates) the file at path and writes each line
// followed by a newline.
func WriteLines(path string, lines []string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	for _, l := range lines {
		if _, err := fmt.Fprintln(w, l); err != nil {
			return err
		}
	}
	return w.Flush()
}

// AppendLine adds one line at the end of the file, creating the file if it
// does not exist yet.
func AppendLine(path, line string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = fmt.Fprintln(f, line)
	return err
}

// CountLines returns the number of lines in the file at path.
// A file that does not exist has zero lines; any other problem is an error.
func CountLines(path string) (int, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return bytes.Count(data, []byte("\n")), nil
}
