package api

import (
	"context"
	"net/http"

	"github.com/pagottoo/skopos/internal/talos"
)

func (s *Server) disks(w http.ResponseWriter, r *http.Request) {
	query(s, w, r, func(ctx context.Context) (talos.Disks, error) {
		return s.reader.Disks(ctx, r.PathValue("ctx"), r.PathValue("node"))
	})
}
