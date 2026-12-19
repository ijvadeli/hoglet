package hoglet

import (
	"io/fs"
	"net/http"
)

// Assets sets the file system used to serve static assets.
func (s *Site) Assets(files fs.FS) {
	s.assets = files

	// Error handling
	assets, err := fs.Sub(files, "assets")
	if err != nil {
		panic(err)
	}

	// Use mux to handle the assets/ path
	s.mux.Handle(
		"/assets/",
		http.StripPrefix(
			"/assets/",
			http.FileServer(http.FS(assets)),
		),
	)
}
