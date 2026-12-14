package client

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newTestServer(t *testing.T) *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /repos/go", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"name": "go", "stars": 125000}`))
	})
	mux.HandleFunc("GET /repos/broken", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"name": "broken", "stars": 1}`, http.StatusInternalServerError)
	})
	// A server that takes far too long to answer.
	mux.HandleFunc("GET /repos/slow", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done(): // the client gave up
		case <-time.After(2 * time.Second):
			w.Write([]byte(`{"name": "slow", "stars": 3}`))
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestGetRepo(t *testing.T) {
	srv := newTestServer(t)
	r, err := GetRepo(context.Background(), srv.Client(), srv.URL, "go")
	if err != nil {
		t.Fatalf("GetRepo(go): unexpected error %v", err)
	}
	if want := (Repo{"go", 125000}); r != want {
		t.Errorf("GetRepo(go) = %+v, want %+v", r, want)
	}
}

func TestGetRepoStatus(t *testing.T) {
	srv := newTestServer(t)
	for _, name := range []string{"broken", "missing"} {
		r, err := GetRepo(context.Background(), srv.Client(), srv.URL, name)
		if err == nil {
			t.Errorf("GetRepo(%s) = %+v, nil; want an error (status was not 200)", name, r)
		}
	}
	_, err := GetRepo(context.Background(), srv.Client(), srv.URL, "missing")
	if err != nil && !strings.Contains(err.Error(), "404") {
		t.Errorf("GetRepo(missing): error %q should mention the status 404", err)
	}
}

func TestGetRepoHonoursContext(t *testing.T) {
	srv := newTestServer(t)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := GetRepo(ctx, srv.Client(), srv.URL, "slow")
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("GetRepo with a 50ms deadline took %v: is the context attached to the request?", elapsed)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("GetRepo with an expired context: err = %v, want one wrapping context.DeadlineExceeded", err)
	}
}

func TestNewClientTimeout(t *testing.T) {
	srv := newTestServer(t)
	c := NewClient(50 * time.Millisecond)

	start := time.Now()
	_, err := GetRepo(context.Background(), c, srv.URL, "slow")
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("client with a 50ms timeout waited %v for a slow server", elapsed)
	}
	if err == nil {
		t.Errorf("client with a 50ms timeout: want an error from a slow server, got nil")
	}
}
