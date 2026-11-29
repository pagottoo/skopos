package api

import (
	"context"
	"net/http"

	"github.com/pagottoo/skopos/internal/talos"
)

func (s *Server) etcd(w http.ResponseWriter, r *http.Request) {
	query(s, w, r, func(ctx context.Context) (talos.Etcd, error) {
		return s.reader.Etcd(ctx, r.PathValue("ctx"))
	})
}
