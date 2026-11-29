package api

import (
	"context"
	"net/http"
)

// query runs a non-streaming Reader call under the server timeout and writes
// either its result as JSON or the mapped error.
func query[T any](s *Server, w http.ResponseWriter, r *http.Request, run func(ctx context.Context) (T, error)) {
	ctx, cancel := context.WithTimeout(r.Context(), s.timeout)
	defer cancel()

	v, err := run(ctx)
	if err != nil {
		writeReaderError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}
