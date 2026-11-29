package api

import (
	"io"
	"net/http"
)

func (s *Server) dmesg(w http.ResponseWriter, r *http.Request) {
	streamLines(w, func() (io.ReadCloser, error) {
		return s.reader.Dmesg(r.Context(), r.PathValue("ctx"), r.PathValue("node"))
	})
}
