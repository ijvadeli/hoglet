package mini

import (
	"net/http"
	"strings"
)

// Setup page struct to pass through data that gets used for the pages
type Page struct {
	Path string
	Data any
}

func (s *Site) Handle(route string, page Page) {
	route = "/" + strings.Trim(route, "/")

	handler := func(w http.ResponseWriter, r *http.Request) {
		s.Render(w, page.Path, page.Data)
	}

	if route == "/" {
		s.mux.HandleFunc("/{$}", handler)
		return
	}

	// Exact match without trailing slash
	s.mux.HandleFunc(route, handler)
	// Exact match with trailing slash
	s.mux.HandleFunc(route+"/{$}", handler)
}

// HandlePage function for easy routing, route + title
func (s *Site) HandlePage(route, title string) {
	name := strings.TrimPrefix(route, "/")

	if name == "" {
		name = "home"
	}

	s.Handle(route, Page{
		Path: "pages/" + name + ".html",
		Data: map[string]any{
			"Title": title,
		},
	})
}
