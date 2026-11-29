package api

import "net/http"

func (s *Server) contexts(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.reader.Contexts())
}
