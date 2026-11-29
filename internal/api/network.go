package api

import (
	"context"
	"net/http"

	"github.com/pagottoo/skopos/internal/talos"
)

func (s *Server) network(w http.ResponseWriter, r *http.Request) {
	query(s, w, r, func(ctx context.Context) (talos.Network, error) {
		return s.reader.Network(ctx, r.PathValue("ctx"), r.PathValue("node"))
	})
}
