package mini

import (
	"html/template"
	"io/fs"
	"net/http"
)

// Site struct that sets up mux server, filesystem and templates
type Site struct {
	mux       *http.ServeMux
	assets    fs.FS
	templates *template.Template
}

// Create new mux server
func New() *Site {
	return &Site{
		mux: http.NewServeMux(),
	}
}

// ResponseWriter and Request to mux server
func (s *Site) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
) {
	s.mux.ServeHTTP(w, r)
}
