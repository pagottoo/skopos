package api

import (
	"context"
	"net/http"

	"github.com/pagottoo/skopos/internal/talos"
)

func (s *Server) services(w http.ResponseWriter, r *http.Request) {
	query(s, w, r, func(ctx context.Context) ([]talos.Service, error) {
		return s.reader.Services(ctx, r.PathValue("ctx"), r.PathValue("node"))
	})
}
