package hoglet

import (
	"net/http"
	"strings"
)

// Page struct to pass through data that gets used for the pages
type Page struct {
	Path string
	Data any
}

// Handle registers a route with its corresponding page and title.
func (s *Site) Handle(route string, page Page) {
	route = "/" + strings.Trim(route, "/")

	handler := func(w http.ResponseWriter, r *http.Request) {
		s.Render(w, page.Path, page.Data)
	}

	// Exact match with home
	if route == "/" {
		s.mux.HandleFunc("/{$}", handler)
		return
	}

	// Exact match without trailing slash
	s.mux.HandleFunc(route, handler)
	// Exact match with trailing slash
	s.mux.HandleFunc(route+"/{$}", handler)
}

// HandlePage registers a route with its corresponding page.
//
// Usage:
// HandlePage("/route", "title")
func (s *Site) HandlePage(route, title string) {
	name := strings.TrimPrefix(route, "/")

	// If the name is empty set to home
	if name == "" {
		name = "home"
	}

	// Use the paths from pages and pass the title
	s.Handle(route, Page{
		Path: "pages/" + name + ".html",
		Data: map[string]any{
			"Title": title,
		},
	})
}
