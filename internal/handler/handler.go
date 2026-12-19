// Package handler contains the HTTP layer: routing, request parsing,
// validation, and response writing. It knows nothing about how data is
// stored; it only talks to the store.Store interface.
package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/varshitaag/URL-shortener/internal/store"
)

// Handler holds the dependencies that the HTTP handlers need. Passing them in
// as fields (dependency injection) instead of using global variables means:
//   - tests can supply a fake or fresh store per test
//   - main.go decides which implementation is used (memory now, Postgres later)
type Handler struct {
	store   store.Store // an interface: any implementation works
	baseURL string      // e.g. "http://localhost:8080", used to build short URLs

	// TODO(week2): replace with distributed ID generator.
	// Temporary shortcut: an atomic counter shared by all requests. It is
	// only correct on a single server and resets on restart, which is exactly
	// the problem Week 2 solves.
	counter atomic.Int64
}

// New is the constructor. It returns *Handler (a pointer) because Handler
// contains an atomic value which must never be copied.
func New(s store.Store, baseURL string) *Handler {
	return &Handler{
		store:   s,
		baseURL: strings.TrimRight(baseURL, "/"), // avoid "http://x//code"
	}
}

// Routes builds the router. It returns http.Handler so tests can call it
// directly with httptest, without starting a real server.
//
// Go 1.22+ patterns look like "METHOD /path/{wildcard}".
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", h.Healthz)
	mux.HandleFunc("POST /shorten", h.Shorten)

	// "/{code}" matches any single path segment. "/healthz" is more specific
	// (a literal beats a wildcard), so the mux sends it to Healthz and there
	// is no conflict. The most specific matching pattern always wins.
	mux.HandleFunc("GET /{code}", h.Redirect)

	return mux
}

// Healthz reports that the process is up. Load balancers and Kubernetes poll
// an endpoint like this to decide whether to send traffic.
func (h *Handler) Healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "ok")
}

// nextCode returns a new short code. strconv.FormatInt(n, 36) renders the
// number using digits 0-9 and letters a-z. Placeholder only; see the TODO above.
func (h *Handler) nextCode() string {
	n := h.counter.Add(1) // atomic increment: safe across goroutines, no mutex needed
	return strconv.FormatInt(n, 36)
}

// errorResponse is the JSON shape of every error we return.
type errorResponse struct {
	Error string `json:"error"`
}

// writeJSON writes v as JSON with the given status code.
// Order matters: headers first, then WriteHeader, then the body.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		// Headers are already sent, so all we can do is log.
		log.Printf("handler: encode response: %v", err)
	}
}

// writeError is a shortcut for the common "status + {"error": "..."}" case.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}
