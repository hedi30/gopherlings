// Error messages in Go get chained together as they travel up the stack:
//
//	load config: read /etc/app/port: open /etc/app/port: permission denied
//
// That only reads well if everyone follows the same conventions, and
// reviewers do check them:
//
//   - lowercase first letter, no trailing punctuation, no "Error:" prefix,
//     no newline. The message gets embedded in someone else's sentence.
//   - Add context the caller does not have: WHAT you were doing and with
//     WHICH input ("parse port %q: ..."). Don't repeat what the wrapped
//     error already says (os errors already contain the path).
//   - Wrap with %w, not %v, so callers can still inspect the cause:
//     errors.Is(err, fs.ErrNotExist), errors.As(err, &pathErr).
//     %v flattens the error into plain text and that information is gone.
//   - Sentinel errors (var ErrX = errors.New("x")) are part of your API;
//     name them ErrSomething and wrap them to add details.
//
// (Rust folks: %w is roughly anyhow's .context() / thiserror's #[source].)
//
// config_test.go checks the messages and the error chains. Fix them.

package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ErrInvalidPort is returned (wrapped) when a port number is not valid.
var ErrInvalidPort = errors.New("invalid port")

// ParsePort parses a TCP port number between 1 and 65535.
func ParsePort(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > 65535 {
		return 0, fmt.Errorf("parse port %q: %w", s, ErrInvalidPort)
	}
	return n, nil
}

// LoadPort reads a port number from the file at path. Surrounding
// whitespace in the file is ignored.
func LoadPort(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("load port: %w", err)
	}
	port, err := ParsePort(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, fmt.Errorf("load port from %s: %w", path, err)
	}
	return port, nil
}
