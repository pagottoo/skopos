package api

import (
	"io/fs"
	"net/http"
	"time"

	"github.com/pagottoo/skopos/internal/talos"
)

type Config struct {
	Reader       talos.Reader
	Resolver     Resolver
	AllowedHosts map[string]bool
	UI           fs.FS         // built frontend; nil serves no UI
	Timeout      time.Duration // limit for each non-streaming query
	Demo         bool          // true when serving built-in demo data
	Version      string        // shown in the UI
	// Token, when set, must be presented by every request (see tokenGate).
	// Empty disables the gate; demo mode has nothing to protect.
	Token string
}

type Server struct {
	reader  talos.Reader
	timeout time.Duration
	demo    bool
	version string
}

type route struct {
	pattern string
	perm    Permission
	handler http.HandlerFunc
}

// routes is the complete API. Every route must declare the permission it
// requires; TestEveryRouteDeclaresAPermission enforces this.
func (s *Server) routes() []route {
	return []route{
		{"GET /api/v1/session", PermRead, s.session},
		{"GET /api/v1/contexts", PermRead, s.contexts},
		{"GET /api/v1/contexts/{ctx}/cluster", PermRead, s.cluster},
		{"GET /api/v1/contexts/{ctx}/etcd", PermRead, s.etcd},
		{"GET /api/v1/contexts/{ctx}/nodes/{node}", PermRead, s.node},
		{"GET /api/v1/contexts/{ctx}/nodes/{node}/services", PermRead, s.services},
		{"GET /api/v1/contexts/{ctx}/nodes/{node}/network", PermRead, s.network},
		{"GET /api/v1/contexts/{ctx}/nodes/{node}/disks", PermRead, s.disks},
		{"GET /api/v1/contexts/{ctx}/nodes/{node}/logs/{service}", PermRead, s.logs},
		{"GET /api/v1/contexts/{ctx}/nodes/{node}/dmesg", PermRead, s.dmesg},
	}
}

// New returns the HTTP handler for the API and the UI.
//
// Middleware order, outermost first: host check, launch token (when set),
// identity, request log.
func New(cfg Config) http.Handler {
	s := &Server{reader: cfg.Reader, timeout: cfg.Timeout, demo: cfg.Demo, version: cfg.Version}

	mux := http.NewServeMux()
	for _, rt := range s.routes() {
		mux.HandleFunc(rt.pattern, require(rt.perm, rt.handler))
	}
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "no such API route")
	})
	if cfg.UI != nil {
		mux.Handle("/", spa(cfg.UI))
	}

	handler := identify(cfg.Resolver, logRequests(mux))
	if cfg.Token != "" {
		handler = tokenGate(cfg.Token, handler)
	}
	return hostCheck(cfg.AllowedHosts, handler)
}
