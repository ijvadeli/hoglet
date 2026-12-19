package hoglet

import (
	"fmt"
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

// New creates a new Site with an initialized HTTP mux.
//
// Recommended to store returned Site in a variable to register routes and configure the server.
func New() *Site {
	fmt.Println("Thanks for using Hoglet!")
	fmt.Println("HTTP Organizer for Go Layouts, Endpoints & Templates")
	return &Site{
		mux: http.NewServeMux(),
	}
}

// ResponseWriter and Request to serve http inputs
func (s *Site) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
) {
	s.mux.ServeHTTP(w, r)
}
