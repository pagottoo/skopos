package api

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// spa serves the embedded UI. Any path that is not an existing file returns
// index.html, so client-side routes survive a page reload.
//
// A binary built without the frontend (plain `go build`) has no index.html;
// it answers with an explanation rather than a listing of the directory.
func spa(ui fs.FS) http.Handler {
	if _, err := fs.Stat(ui, "index.html"); err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "The Skopos web UI was not included in this build. "+
				"Build with `make build`. The API is available under /api/v1.",
				http.StatusServiceUnavailable)
		})
	}

	files := http.FileServerFS(ui)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name != "" {
			if info, err := fs.Stat(ui, name); err != nil || info.IsDir() {
				r = r.Clone(r.Context())
				r.URL.Path = "/"
			}
		}
		files.ServeHTTP(w, r)
	})
}
