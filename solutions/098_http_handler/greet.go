// An HTTP handler in Go is just a function:
//
//	func(w http.ResponseWriter, r *http.Request)
//
// r is the request (r.Method, r.URL.Query(), r.Header, r.Body...).
// w is how you answer, and ORDER MATTERS:
//
//	w.Header().Set("Content-Type", "text/plain")  // 1. headers
//	w.WriteHeader(http.StatusTeapot)               // 2. status code
//	w.Write([]byte("short and stout"))             // 3. body
//
// The first Write sends the headers with status 200 if you did not call
// WriteHeader yet. After that, header changes and WriteHeader calls are
// silently ignored (the real server logs "superfluous WriteHeader call").
// Also: writing an error response does not stop your function. Forget the
// `return` and you happily keep writing the success body after it.
//
// To test handlers you do not need a real port: httptest.NewRecorder() is a
// ResponseWriter that records everything, and httptest.NewServer starts a
// real server on localhost for client-side tests. Look at greet_test.go.
//
// Fix Greet so the tests pass.

package handler

import (
	"encoding/json"
	"net/http"
)

// Greet handles GET /greet?name=X. It answers with the JSON
// {"greeting":"Hello, X!"}, or with status 400 and {"error":"missing name"}
// when there is no name. Every response is JSON.
func Greet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	name := r.URL.Query().Get("name")
	if name == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "missing name"})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"greeting": "Hello, " + name + "!"})
}
