package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func do(t *testing.T, srv *httptest.Server, method, path, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, strings.TrimSpace(string(data))
}

func TestAPI(t *testing.T) {
	srv := httptest.NewServer(NewServer())
	defer srv.Close()

	steps := []struct {
		method, path, body string
		status             int
		want               string // expected body; "" means "don't care"
	}{
		{"GET", "/items", "", 200, `[]`},
		{"GET", "/items/b", "", 404, ""},
		{"PUT", "/items/b", `{"name": "bolt"}`, 200, `{"id":"b","name":"bolt"}`},
		{"PUT", "/items/c", `{"name": "cog"}`, 200, `{"id":"c","name":"cog"}`},
		{"PUT", "/items/a", `{"name": "axle"}`, 200, `{"id":"a","name":"axle"}`},
		{"PUT", "/items/x", `{"name": `, 400, ""},
		{"GET", "/items/b", "", 200, `{"id":"b","name":"bolt"}`},
		{"PUT", "/items/b", `{"name": "big bolt"}`, 200, `{"id":"b","name":"big bolt"}`},
		{"GET", "/items", "", 200, `[{"id":"a","name":"axle"},{"id":"b","name":"big bolt"},{"id":"c","name":"cog"}]`},
		{"DELETE", "/items/a", "", 405, ""},
		{"POST", "/items", `{"name": "nope"}`, 405, ""},
	}
	for _, s := range steps {
		status, body := do(t, srv, s.method, s.path, s.body)
		if status != s.status {
			t.Errorf("%s %s: status %d, want %d (body %q)", s.method, s.path, status, s.status, body)
			continue
		}
		if s.want != "" && body != s.want {
			t.Errorf("%s %s: body %s, want %s", s.method, s.path, body, s.want)
		}
	}
}

// Run the list a few times: random map order must not leak into the output.
func TestListIsSorted(t *testing.T) {
	srv := httptest.NewServer(NewServer())
	defer srv.Close()
	for _, id := range []string{"e", "d", "c", "b", "a"} {
		do(t, srv, "PUT", "/items/"+id, `{"name": "`+id+`"}`)
	}
	want := `[{"id":"a","name":"a"},{"id":"b","name":"b"},{"id":"c","name":"c"},{"id":"d","name":"d"},{"id":"e","name":"e"}]`
	for range 10 {
		if _, body := do(t, srv, "GET", "/items", ""); body != want {
			t.Fatalf("GET /items = %s, want %s", body, want)
		}
	}
}
