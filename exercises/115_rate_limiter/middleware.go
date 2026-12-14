package ratelimit

import "net/http"

// Middleware wraps next so that every request takes one token from l.
// Requests that get a token are passed to next unchanged. Others get
// 429 Too Many Requests, a Retry-After header holding the number of whole
// seconds until a token is available (Delay rounded UP, and at least 1), and
// a short plain-text body; next is not called.
func Middleware(l *Limiter, next http.Handler) http.Handler {
	// TODO: return an http.HandlerFunc that calls next or answers 429.
	// http.Error writes a plain-text error body for you.
	panic("TODO")
}
