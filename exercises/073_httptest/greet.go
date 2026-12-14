// Package net/http/httptest lets you test HTTP handlers without opening a
// port. A handler is just something with ServeHTTP(w, r), so you call it
// directly, with a fake request and a recorder for the response:
//
//	req := httptest.NewRequest(http.MethodGet, "/greet?name=Ada", nil)
//	rec := httptest.NewRecorder()
//	h.ServeHTTP(rec, req)
//
//	rec.Code                       // status code (200 if never set)
//	rec.Header().Get("Content-Type")
//	rec.Body.String()              // or decode it: json.NewDecoder(rec.Body)
//
// (httptest.NewServer starts a real server on localhost when you need to
// test a client or the full stack. Recorders are faster and simpler.)
//
// Handler below is correct. Your job, in greet_test.go, is to finish
// checkGreetHandler so it checks the whole contract described on Handler.
// meta_test.go runs your checks against five subtly broken handlers, and
// each one must make your checks fail. Like a reviewer asking "but would
// your test have caught it?".
//
// Tips: compare decoded JSON rather than raw strings when you can (it
// avoids caring about spacing and the encoder's trailing newline), and put
// the request in your failure messages: "GET /greet: status = 500, want 200".

package greet

import (
	"encoding/json"
	"net/http"
)

type response struct {
	Greeting string `json:"greeting"`
}

// Handler serves greetings:
//
//   - GET /greet?name=Ada -> 200, Content-Type: application/json,
//     body {"greeting":"Hello, Ada!"}
//   - GET without a name (or with an empty one) -> 400 Bad Request
//   - any other method -> 405 Method Not Allowed, with header "Allow: GET"
func Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		name := r.URL.Query().Get("name")
		if name == "" {
			http.Error(w, "missing name", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response{Greeting: "Hello, " + name + "!"})
	})
}
