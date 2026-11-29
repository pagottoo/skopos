package api

import "net/http"

type sessionResponse struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
	Demo        bool     `json:"demo"`
	Version     string   `json:"version"`
}

// session tells the UI who the caller is and what they may do, so it can hide
// what is not permitted, and which build it is talking to. The backend check
// in require is the real enforcement.
func (s *Server) session(w http.ResponseWriter, r *http.Request) {
	id := identityFrom(r.Context())
	writeJSON(w, http.StatusOK, sessionResponse{
		Name:        id.Name,
		Permissions: id.Permissions(),
		Demo:        s.demo,
		Version:     s.version,
	})
}
