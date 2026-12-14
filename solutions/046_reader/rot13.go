// io.Reader is the most important interface in Go:
//
//	type Reader interface {
//		Read(p []byte) (n int, err error)
//	}
//
// Files, network connections, HTTP bodies, gzip streams and strings all
// implement it, so anything that takes an io.Reader works with all of
// them. Readers WRAP other readers to transform a stream (gzip.NewReader(f),
// bufio.NewReader(conn), ...). You're going to write one.
//
// The contract, which is easy to get subtly wrong:
//   - Read fills SOME of p (not necessarily all of it) and returns n, the
//     number of bytes it put there. Only p[:n] is valid.
//   - At the end of the stream it returns io.EOF. It may return n > 0 AND
//     an error in the same call, so handle the n bytes first, then look
//     at err.
//
// Write Read for rot13Reader. It reads from the wrapped reader into p,
// applies rot13 to the bytes that were actually read, and passes the
// error through unchanged.

package rot13

import "io"

type rot13Reader struct {
	r io.Reader
}

// NewReader returns a reader that rot13-decodes everything read from r.
func NewReader(r io.Reader) io.Reader {
	return rot13Reader{r: r}
}

// rot13 rotates ASCII letters by 13 places, leaving everything else alone.
func rot13(b byte) byte {
	switch {
	case 'a' <= b && b <= 'z':
		return 'a' + (b-'a'+13)%26
	case 'A' <= b && b <= 'Z':
		return 'A' + (b-'A'+13)%26
	}
	return b
}

func (rr rot13Reader) Read(p []byte) (int, error) {
	n, err := rr.r.Read(p)
	for i := range p[:n] {
		p[i] = rot13(p[i])
	}
	return n, err
}
