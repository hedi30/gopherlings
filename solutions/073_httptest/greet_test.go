package greet

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGreet(t *testing.T) {
	checkGreetHandler(t, Handler())
}

// checkGreetHandler checks that h follows the contract documented on
// Handler. It takes testing.TB and the handler as parameters so that
// meta_test.go can run it against broken handlers too.
func checkGreetHandler(t testing.TB, h http.Handler) {
	t.Helper()

	// The happy path. Here's how one check looks:
	req := httptest.NewRequest(http.MethodGet, "/greet?name=Ada", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET /greet?name=Ada: status = %d, want %d", rec.Code, http.StatusOK)
	}

	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("GET /greet?name=Ada: Content-Type = %q, want %q", ct, "application/json")
	}
	var body struct {
		Greeting string `json:"greeting"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Errorf("GET /greet?name=Ada: body is not JSON: %v", err)
	} else if want := "Hello, Ada!"; body.Greeting != want {
		t.Errorf("GET /greet?name=Ada: greeting = %q, want %q", body.Greeting, want)
	}

	for _, target := range []string{"/greet", "/greet?name="} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("GET %s: status = %d, want %d", target, rec.Code, http.StatusBadRequest)
		}
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/greet?name=Ada", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /greet?name=Ada: status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
	if allow := rec.Header().Get("Allow"); allow != http.MethodGet {
		t.Errorf("POST /greet?name=Ada: Allow = %q, want %q", allow, http.MethodGet)
	}
}
