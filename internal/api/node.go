package api

import (
	"context"
	"net/http"

	"github.com/pagottoo/skopos/internal/talos"
)

func (s *Server) node(w http.ResponseWriter, r *http.Request) {
	query(s, w, r, func(ctx context.Context) (talos.NodeOverview, error) {
		return s.reader.Node(ctx, r.PathValue("ctx"), r.PathValue("node"))
	})
}
