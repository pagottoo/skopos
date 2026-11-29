package api

import (
	"context"
	"net/http"

	"github.com/pagottoo/skopos/internal/talos"
)

func (s *Server) cluster(w http.ResponseWriter, r *http.Request) {
	query(s, w, r, func(ctx context.Context) (talos.Cluster, error) {
		return s.reader.Cluster(ctx, r.PathValue("ctx"))
	})
}
