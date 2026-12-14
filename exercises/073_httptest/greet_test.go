package greet

import (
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

	// TODO: check the Content-Type and the JSON body of that response.
	// TODO: check that a GET without a name gives 400.
	// TODO: check that a POST gives 405 with an "Allow: GET" header.
	t.Fatal("TODO: finish checkGreetHandler")
}
