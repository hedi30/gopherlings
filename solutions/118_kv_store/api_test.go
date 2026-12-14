package kv

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// call sends one request straight to the handler (no network involved).
func call(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, r))
	return rec
}

// decode unmarshals the recorded body into a generic map and checks the
// Content-Type.
func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("response body %q is not a JSON object: %v", rec.Body.String(), err)
	}
	return m
}

func wantStatus(t *testing.T, rec *httptest.ResponseRecorder, method, path string, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("%s %s: status %d, want %d (body %q)", method, path, rec.Code, want, rec.Body.String())
	}
}

func TestAPIRoundTrip(t *testing.T) {
	clk := newTestClock()
	s := NewStore(clk.Now)
	h := NewHandler(s)

	rec := call(t, h, "PUT", "/kv/greeting", `{"value": "hello"}`)
	wantStatus(t, rec, "PUT", "/kv/greeting", http.StatusNoContent)
	if rec.Body.Len() != 0 {
		t.Errorf("204 response has a body: %q", rec.Body.String())
	}
	if v, _ := s.Get("greeting"); v != "hello" {
		t.Fatalf("PUT did not store the value: store has %q", v)
	}

	rec = call(t, h, "GET", "/kv/greeting", "")
	wantStatus(t, rec, "GET", "/kv/greeting", http.StatusOK)
	m := decode(t, rec)
	if m["key"] != "greeting" || m["value"] != "hello" {
		t.Errorf("GET /kv/greeting = %v, want key=greeting value=hello", m)
	}
	if _, has := m["ttl_seconds"]; has {
		t.Errorf("GET of a key without TTL included ttl_seconds: %v (use omitempty)", m)
	}

	rec = call(t, h, "DELETE", "/kv/greeting", "")
	wantStatus(t, rec, "DELETE", "/kv/greeting", http.StatusNoContent)
	rec = call(t, h, "GET", "/kv/greeting", "")
	wantStatus(t, rec, "GET", "/kv/greeting", http.StatusNotFound)
	if m := decode(t, rec); m["error"] != "key not found" {
		t.Errorf(`404 body = %v, want {"error": "key not found"}`, m)
	}
	rec = call(t, h, "DELETE", "/kv/greeting", "")
	wantStatus(t, rec, "DELETE", "/kv/greeting", http.StatusNotFound)
	decode(t, rec)
}

func TestAPITTL(t *testing.T) {
	clk := newTestClock()
	h := NewHandler(NewStore(clk.Now))
	wantStatus(t, call(t, h, "PUT", "/kv/session", `{"value": "abc", "ttl_seconds": 10}`), "PUT", "/kv/session", http.StatusNoContent)
	wantStatus(t, call(t, h, "PUT", "/kv/blip", `{"value": "x", "ttl_seconds": 0.5}`), "PUT", "/kv/blip", http.StatusNoContent)

	clk.Advance(2500 * time.Millisecond)
	rec := call(t, h, "GET", "/kv/session", "")
	wantStatus(t, rec, "GET", "/kv/session", http.StatusOK)
	if m := decode(t, rec); m["ttl_seconds"] != 8.0 {
		t.Errorf("ttl_seconds = %v with 7.5s left, want 8 (rounded up)", m["ttl_seconds"])
	}
	wantStatus(t, call(t, h, "GET", "/kv/blip", ""), "GET", "/kv/blip", http.StatusNotFound)

	clk.Advance(7500 * time.Millisecond)
	wantStatus(t, call(t, h, "GET", "/kv/session", ""), "GET", "/kv/session", http.StatusNotFound)
}

func TestAPIList(t *testing.T) {
	h := NewHandler(NewStore(newTestClock().Now))
	rec := call(t, h, "GET", "/kv", "")
	wantStatus(t, rec, "GET", "/kv", http.StatusOK)
	if got := strings.TrimSpace(rec.Body.String()); got != `{"keys":[]}` {
		t.Errorf(`GET /kv on empty store = %s, want {"keys":[]} (an empty array, not null)`, got)
	}
	for _, k := range []string{"b", "a", "c"} {
		call(t, h, "PUT", "/kv/"+k, `{"value": "`+k+`"}`)
	}
	rec = call(t, h, "GET", "/kv", "")
	if got := strings.TrimSpace(rec.Body.String()); got != `{"keys":["a","b","c"]}` {
		t.Errorf(`GET /kv = %s, want {"keys":["a","b","c"]}`, got)
	}
}

func TestAPIBadRequests(t *testing.T) {
	h := NewHandler(NewStore(newTestClock().Now))
	tests := []struct {
		name, body, wantErr string
	}{
		{"not JSON", `hello`, "invalid JSON"},
		{"empty body", ``, "invalid JSON"},
		{"wrong type", `{"value": 42}`, "invalid JSON"},
		{"unknown field", `{"value": "x", "colour": "red"}`, "invalid JSON"},
		{"missing value", `{"ttl_seconds": 5}`, `missing "value"`},
		{"negative ttl", `{"value": "x", "ttl_seconds": -1}`, "ttl_seconds must not be negative"},
		{"too big", `{"value": "` + strings.Repeat("x", 2<<20) + `"}`, "invalid JSON"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := call(t, h, "PUT", "/kv/k", tt.body)
			wantStatus(t, rec, "PUT", "/kv/k", http.StatusBadRequest)
			m := decode(t, rec)
			if msg, _ := m["error"].(string); !strings.HasPrefix(msg, tt.wantErr) {
				t.Errorf("error = %q, want it to start with %q", msg, tt.wantErr)
			}
		})
	}
	if rec := call(t, h, "GET", "/kv/k", ""); rec.Code != http.StatusNotFound {
		t.Errorf("a rejected PUT stored something: GET /kv/k = %d", rec.Code)
	}
}

func TestAPIRouting(t *testing.T) {
	h := NewHandler(NewStore(newTestClock().Now))
	rec := call(t, h, "POST", "/kv/x", `{"value": "x"}`)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /kv/x: status %d, want 405", rec.Code)
	}
	if allow := rec.Header().Get("Allow"); !strings.Contains(allow, "PUT") || !strings.Contains(allow, "DELETE") {
		t.Errorf("POST /kv/x: Allow = %q, want it to list GET, PUT and DELETE (use method patterns)", allow)
	}
	if rec := call(t, h, "GET", "/nope", ""); rec.Code != http.StatusNotFound {
		t.Errorf("GET /nope: status %d, want 404", rec.Code)
	}
	if rec := call(t, h, "GET", "/kv/a/b", ""); rec.Code != http.StatusNotFound {
		t.Errorf("GET /kv/a/b: status %d, want 404 ({key} is a single path segment)", rec.Code)
	}
}

func TestAPIOverRealHTTP(t *testing.T) {
	// Same API, but through a real listener and http.Client.
	srv := httptest.NewServer(NewHandler(NewStore(nil)))
	defer srv.Close()

	req, err := http.NewRequest("PUT", srv.URL+"/kv/lang", strings.NewReader(`{"value":"Go"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("PUT status %d, want 204", resp.StatusCode)
	}

	resp, err = srv.Client().Get(srv.URL + "/kv/lang")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var got getResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got != (getResponse{Key: "lang", Value: "Go"}) {
		t.Errorf("GET /kv/lang = %+v", got)
	}
}
