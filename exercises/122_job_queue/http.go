package jobqueue

import (
	"encoding/json"
	"net/http"
)

// Handler returns the queue's HTTP API:
//
//	POST /jobs        {"payload": "..."}  -> 202 {"id": "job-1"}
//	GET  /jobs/{id}                       -> 200 JobInfo | 404
//	GET  /status                          -> 200 Stats
//
// Errors are {"error": "..."}: 400 for a bad body, 404 for an unknown job,
// 503 Service Unavailable when Submit fails (queue full or shut down).
func (q *Queue) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /jobs", q.handleSubmit)
	mux.HandleFunc("GET /jobs/{id}", q.handleJob)
	mux.HandleFunc("GET /status", q.handleStatus)
	return mux
}

func (q *Queue) handleSubmit(w http.ResponseWriter, r *http.Request) {
	// TODO
	panic("TODO")
}

func (q *Queue) handleJob(w http.ResponseWriter, r *http.Request) {
	// TODO
	panic("TODO")
}

func (q *Queue) handleStatus(w http.ResponseWriter, r *http.Request) {
	// TODO
	panic("TODO")
}

// writeJSON writes v as JSON with the given status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
