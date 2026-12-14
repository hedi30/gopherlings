package kv

import (
	"encoding/json"
	"net/http"
)

// maxBody is the largest request body the API accepts.
const maxBody = 1 << 20

// putRequest is the JSON body of PUT /kv/{key}. Value is a pointer so that a
// missing "value" can be told apart from an empty string.
type putRequest struct {
	Value      *string `json:"value"`
	TTLSeconds float64 `json:"ttl_seconds,omitempty"`
}

// getResponse is the JSON body returned by GET /kv/{key}. TTLSeconds is the
// remaining lifetime rounded UP to whole seconds; it is omitted for keys
// that never expire.
type getResponse struct {
	Key        string `json:"key"`
	Value      string `json:"value"`
	TTLSeconds int    `json:"ttl_seconds,omitempty"`
}

// keysResponse is the JSON body returned by GET /kv.
type keysResponse struct {
	Keys []string `json:"keys"`
}

// errorResponse is the JSON body of every error.
type errorResponse struct {
	Error string `json:"error"`
}

// NewHandler returns the HTTP API for s:
//
//	GET    /kv        list keys        200 {"keys": [...]}
//	GET    /kv/{key}  read a key       200 {"key", "value", "ttl_seconds"?} | 404
//	PUT    /kv/{key}  write a key      204 | 400
//	DELETE /kv/{key}  delete a key     204 | 404
//
// Errors are JSON too: {"error": "..."}. See README.md for details.
func NewHandler(s *Store) http.Handler {
	// TODO: create an http.NewServeMux and register the four routes on h's methods.
	panic("TODO")
}

type handler struct {
	store *Store
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	// TODO
	panic("TODO")
}

func (h *handler) get(w http.ResponseWriter, r *http.Request) {
	// TODO
	panic("TODO")
}

func (h *handler) put(w http.ResponseWriter, r *http.Request) {
	// TODO: limit the body, decode strictly, validate, store, answer 204.
	panic("TODO")
}

func (h *handler) delete(w http.ResponseWriter, r *http.Request) {
	// TODO
	panic("TODO")
}

// writeJSON writes v as JSON with the given status code.
// Headers must be set BEFORE WriteHeader - afterwards they are ignored.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // the status is already sent; nothing useful to do on error
}

// writeError writes {"error": msg} with the given status code.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}
