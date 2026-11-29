package api

import (
	"io"
	"net/http"
)

func (s *Server) logs(w http.ResponseWriter, r *http.Request) {
	streamLines(w, func() (io.ReadCloser, error) {
		return s.reader.Logs(r.Context(), r.PathValue("ctx"), r.PathValue("node"), r.PathValue("service"))
	})
}
