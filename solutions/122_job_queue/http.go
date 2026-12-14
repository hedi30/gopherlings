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
	var req struct {
		Payload string `json:"payload"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON: " + err.Error()})
		return
	}
	id, err := q.Submit(req.Payload)
	if err != nil { // ErrQueueFull or ErrClosed
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"id": id})
}

func (q *Queue) handleJob(w http.ResponseWriter, r *http.Request) {
	info, ok := q.Job(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "job not found"})
		return
	}
	writeJSON(w, http.StatusOK, info)
}

func (q *Queue) handleStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, q.Stats())
}

// writeJSON writes v as JSON with the given status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
