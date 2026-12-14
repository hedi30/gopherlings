package handler

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGreetRecorder(t *testing.T) {
	cases := []struct {
		url    string
		status int
		body   string
	}{
		{"/greet?name=Gopher", http.StatusOK, `{"greeting":"Hello, Gopher!"}` + "\n"},
		{"/greet", http.StatusBadRequest, `{"error":"missing name"}` + "\n"},
		{"/greet?name=", http.StatusBadRequest, `{"error":"missing name"}` + "\n"},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodGet, c.url, nil)
		rec := httptest.NewRecorder()
		Greet(rec, req)
		res := rec.Result() // the response as the client would see it

		if res.StatusCode != c.status {
			t.Errorf("GET %s: status %d, want %d", c.url, res.StatusCode, c.status)
		}
		if got := res.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("GET %s: Content-Type %q, want %q", c.url, got, "application/json")
		}
		if got := rec.Body.String(); got != c.body {
			t.Errorf("GET %s: body %q, want %q", c.url, got, c.body)
		}
	}
}

// The same handler behind a real (local) HTTP server.
func TestGreetServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(Greet))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/greet")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("GET /greet: status %d, want %d (body %q)", resp.StatusCode, http.StatusBadRequest, body)
	}
}
