// Package api serves the Skopos HTTP API and the embedded UI.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/pagottoo/skopos/internal/talos"
)

// errorBody is the single error envelope used by every API response.
type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	// Stops a browser from interpreting a response as script if another site
	// loads an API URL through a <script> tag.
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("encode response", "err", err)
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{Error: errorDetail{Code: code, Message: message}})
}

// writeReaderError maps an error from talos.Reader to an HTTP response.
func writeReaderError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, talos.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, context.Canceled):
		// The client went away. 499 is the conventional "client closed
		// request" status; nobody reads the body, but the log shows it was
		// not an upstream failure.
		writeError(w, 499, "canceled", err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		writeError(w, http.StatusGatewayTimeout, "timeout", err.Error())
	default:
		writeError(w, http.StatusBadGateway, "upstream_error", err.Error())
	}
}
