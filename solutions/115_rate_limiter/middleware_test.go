package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestMiddleware(t *testing.T) {
	clk := newFakeClock()
	l := New(0.5, 2, clk) // a token every 2s
	calls := 0
	h := Middleware(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Write([]byte("hello"))
	}))

	do := func() *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
		return rec
	}

	for i := range 2 {
		if rec := do(); rec.Code != http.StatusOK || rec.Body.String() != "hello" {
			t.Fatalf("request #%d: got %d %q, want 200 \"hello\"", i+1, rec.Code, rec.Body.String())
		}
	}
	rec := do()
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("3rd request: status %d, want 429", rec.Code)
	}
	if got := rec.Header().Get("Retry-After"); got != "2" {
		t.Errorf("Retry-After = %q, want \"2\" (seconds until the next token)", got)
	}
	if calls != 2 {
		t.Errorf("next handler was called %d times, want 2 (not for rejected requests)", calls)
	}

	clk.Advance(1500 * time.Millisecond) // 0.75 tokens, 0.5s to go
	rec = do()
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("request after 1.5s: status %d, want 429", rec.Code)
	}
	if got := rec.Header().Get("Retry-After"); got != "1" {
		t.Errorf("Retry-After = %q with 0.5s to go, want \"1\" (round up, at least 1)", got)
	}

	clk.Advance(500 * time.Millisecond)
	if rec := do(); rec.Code != http.StatusOK {
		t.Errorf("request after the refill: status %d, want 200", rec.Code)
	}
}
