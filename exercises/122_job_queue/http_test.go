package jobqueue

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

var errBad = errors.New("bad payload")

func doJSON(t *testing.T, h http.Handler, method, path, body string) (int, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("%s %s: Content-Type = %q, want application/json", method, path, ct)
	}
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("%s %s: body %q is not a JSON object: %v", method, path, rec.Body.String(), err)
	}
	return rec.Code, m
}

func TestHTTP(t *testing.T) {
	release := make(chan struct{})
	q := New(func(ctx context.Context, payload string) error {
		<-release
		if payload == "bad" {
			return Permanent(errBad)
		}
		return nil
	}, Options{Workers: 1, QueueSize: 1})
	h := q.Handler()

	code, m := doJSON(t, h, "POST", "/jobs", `{"payload": "hello"}`)
	if code != http.StatusAccepted || m["id"] != "job-1" {
		t.Fatalf(`POST /jobs = %d %v, want 202 {"id": "job-1"}`, code, m)
	}
	waitState(t, q, "job-1", Running)
	code, m = doJSON(t, h, "POST", "/jobs", `{"payload": "bad"}`)
	if code != http.StatusAccepted || m["id"] != "job-2" {
		t.Fatalf(`POST /jobs = %d %v, want 202 {"id": "job-2"}`, code, m)
	}
	code, m = doJSON(t, h, "POST", "/jobs", `{"payload": "overflow"}`)
	if code != http.StatusServiceUnavailable || m["error"] != ErrQueueFull.Error() {
		t.Errorf("POST /jobs on a full queue = %d %v, want 503 with the ErrQueueFull message", code, m)
	}

	code, m = doJSON(t, h, "GET", "/status", "")
	if code != http.StatusOK || m["queued"] != 1.0 || m["running"] != 1.0 || m["succeeded"] != 0.0 {
		t.Errorf("GET /status = %d %v, want 200 with queued=1 running=1 succeeded=0", code, m)
	}

	for _, body := range []string{`nope`, `{"payload": 5}`, `{"payload": "x", "extra": 1}`} {
		code, m = doJSON(t, h, "POST", "/jobs", body)
		if msg, _ := m["error"].(string); code != http.StatusBadRequest || !strings.HasPrefix(msg, "invalid JSON") {
			t.Errorf("POST /jobs %s = %d %v, want 400 with an \"invalid JSON...\" error", body, code, m)
		}
	}

	close(release)
	shutdown(t, q)

	code, m = doJSON(t, h, "GET", "/jobs/job-1", "")
	if code != http.StatusOK || m["id"] != "job-1" || m["payload"] != "hello" || m["state"] != "succeeded" || m["attempts"] != 1.0 {
		t.Errorf("GET /jobs/job-1 = %d %v", code, m)
	}
	if _, has := m["last_error"]; has {
		t.Errorf("GET /jobs/job-1 includes last_error for a successful job: %v (omitempty)", m)
	}
	code, m = doJSON(t, h, "GET", "/jobs/job-2", "")
	if code != http.StatusOK || m["state"] != "failed" || m["last_error"] != "bad payload" {
		t.Errorf("GET /jobs/job-2 = %d %v, want state failed, last_error \"bad payload\"", code, m)
	}
	code, m = doJSON(t, h, "GET", "/jobs/job-42", "")
	if code != http.StatusNotFound || m["error"] != "job not found" {
		t.Errorf(`GET /jobs/job-42 = %d %v, want 404 {"error": "job not found"}`, code, m)
	}
	code, m = doJSON(t, h, "GET", "/status", "")
	if code != http.StatusOK || m["succeeded"] != 1.0 || m["failed"] != 1.0 || m["canceled"] != 0.0 {
		t.Errorf("GET /status after shutdown = %d %v", code, m)
	}
	code, m = doJSON(t, h, "POST", "/jobs", `{"payload": "late"}`)
	if code != http.StatusServiceUnavailable || m["error"] != ErrClosed.Error() {
		t.Errorf("POST /jobs after shutdown = %d %v, want 503 with the ErrClosed message", code, m)
	}
}
