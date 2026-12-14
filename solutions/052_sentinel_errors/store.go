// errors.New creates a brand new error value each time it runs:
//
//	errors.New("not found") == errors.New("not found") // false! different values
//
// So when callers need to RECOGNIZE a specific error, a package declares
// it once, as an exported package-level variable. That is a SENTINEL
// error:
//
//	var ErrNotFound = errors.New("store: not found")
//
// The callers then compare against it. The standard library is full of
// these: io.EOF, sql.ErrNoRows, fs.ErrNotExist, context.Canceled.
// Conventions: the name starts with Err, and the message is lowercase,
// with no trailing punctuation, often prefixed with the package name.
//
// (In Rust you'd add a variant to an error enum. In Go a sentinel is
// just a value.)
//
// == works here because Get returns the sentinel itself. Once errors get
// wrapped (next exercise), you'll need errors.Is instead.
//
// Get makes up a new error every time, and ErrEmptyKey doesn't exist yet.

package store

import "errors"

// Errors returned by Store.Get.
var (
	ErrNotFound = errors.New("store: not found")
	ErrEmptyKey = errors.New("store: empty key")
)

// Store is a tiny key-value store.
type Store map[string]string

// Get returns the value for key, ErrEmptyKey if key is "", or ErrNotFound
// if there is no such key.
func (s Store) Get(key string) (string, error) {
	if key == "" {
		return "", ErrEmptyKey
	}
	v, ok := s[key]
	if !ok {
		return "", ErrNotFound
	}
	return v, nil
}

// GetOr is like Get, but returns def instead of ErrNotFound.
// Other errors are passed through.
func GetOr(s Store, key, def string) (string, error) {
	v, err := s.Get(key)
	if err == ErrNotFound {
		return def, nil
	}
	if err != nil {
		return "", err
	}
	return v, nil
}
