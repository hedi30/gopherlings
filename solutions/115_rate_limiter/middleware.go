package ratelimit

import (
	"math"
	"net/http"
	"strconv"
)

// Middleware wraps next so that every request takes one token from l.
// Requests that get a token are passed to next unchanged. Others get
// 429 Too Many Requests, a Retry-After header holding the number of whole
// seconds until a token is available (Delay rounded UP, and at least 1), and
// a short plain-text body; next is not called.
func Middleware(l *Limiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if l.Allow() {
			next.ServeHTTP(w, r)
			return
		}
		secs := max(1, int(math.Ceil(l.Delay().Seconds())))
		w.Header().Set("Retry-After", strconv.Itoa(secs))
		http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
	})
}
