// `defer f.Close()` is everywhere in Go, and for files you only READ it's
// fine. But for WRITES, Close can be where the error shows up: buffered
// data is flushed, the disk turns out to be full, NFS fails... and
// `defer f.Close()` throws that error away. Your function reports
// success, and the data is gone.
//
// The fix combines two things you know: a NAMED result and a deferred
// closure that can change it:
//
//	func save(...) (err error) {
//		...
//		defer func() {
//			if cerr := f.Close(); cerr != nil && err == nil {
//				err = cerr // report Close's error, unless we already have one
//			}
//		}()
//		...
//	}
//
// Or keep both errors: `err = errors.Join(err, f.Close())`.
//
// Careful with shadowing: inside the body, `if _, err := ...; err != nil`
// declares a NEW err. That's fine as long as you `return` it, because
// return assigns to the named result before the deferred function runs.
//
// The tests use a fake writer whose Close fails, like a full disk.
// Make Save report it, but never hide an earlier write error behind it.

package save

import (
	"fmt"
	"io"
)

// Save writes lines to w, one per line, and closes w. It returns the
// first error from writing or, if writing succeeded, the error from Close.
func Save(w io.WriteCloser, lines []string) (err error) {
	defer func() {
		if cerr := w.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()
	for _, line := range lines {
		if _, err := io.WriteString(w, line+"\n"); err != nil {
			return fmt.Errorf("save: %w", err)
		}
	}
	return nil
}
