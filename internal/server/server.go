// Package server defines the HTTP API of Tourmadle.
package server

import (
	"io"
	"net/http"
)

// New returns the handler with all the application routes.
func New() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealthz)
	return mux
}

func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	// A write error means the client has gone away: nothing useful to do.
	_, _ = io.WriteString(w, `{"status":"ko"}`)
}
