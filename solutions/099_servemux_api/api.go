// Since Go 1.22 the standard http.ServeMux understands methods and
// wildcards, so a small JSON API needs no router library:
//
//	mux := http.NewServeMux()
//	mux.HandleFunc("GET /posts", listPosts)          // only GET (and HEAD)
//	mux.HandleFunc("GET /posts/{id}", getPost)       // {id} matches one segment
//	mux.HandleFunc("DELETE /posts/{id}", deletePost)
//
//	func getPost(w http.ResponseWriter, r *http.Request) {
//		id := r.PathValue("id")                      // name must match exactly
//	}
//
// A pattern without a method matches EVERY method. With methods, a request
// to a known path with the wrong method gets 405 Method Not Allowed for free.
// Note: the syntax is {id}, not :id - ":id" would be matched literally.
//
// Two more things that bite:
//   - Handlers run concurrently, one goroutine per request: shared maps need
//     a mutex.
//   - Map iteration order is random, and a nil slice encodes as null.
//     API clients want a stable order and [] for "nothing".
//
// Make the tests in api_test.go pass. The routes are:
//
//	GET /items          list all items, sorted by id
//	GET /items/{id}     one item, or 404
//	PUT /items/{id}     create or replace an item, answers 200 with the item

package api

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"sync"
)

// Item is what the API stores.
type Item struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Server is an in-memory item API. It implements http.Handler.
type Server struct {
	mu    sync.Mutex
	items map[string]Item
	mux   *http.ServeMux
}

// NewServer returns a Server with its routes registered.
func NewServer() *Server {
	s := &Server{items: map[string]Item{}, mux: http.NewServeMux()}
	s.mux.HandleFunc("GET /items", s.list)
	s.mux.HandleFunc("GET /items/{id}", s.get)
	s.mux.HandleFunc("PUT /items/{id}", s.put)
	return s
}

// ServeHTTP makes Server an http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	items := make([]Item, 0, len(s.items))
	for _, it := range s.items {
		items = append(items, it)
	}
	s.mu.Unlock()

	slices.SortFunc(items, func(a, b Item) int { return strings.Compare(a.ID, b.ID) })
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mu.Lock()
	it, ok := s.items[id]
	s.mu.Unlock()
	if !ok {
		http.Error(w, "item not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, it)
}

func (s *Server) put(w http.ResponseWriter, r *http.Request) {
	var it Item
	if err := json.NewDecoder(r.Body).Decode(&it); err != nil {
		http.Error(w, "bad JSON: "+err.Error(), http.StatusBadRequest)
		return
	}
	it.ID = r.PathValue("id")
	s.mu.Lock()
	s.items[it.ID] = it
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, it)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
