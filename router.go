package mini

import (
	"net/http"
)

// Setup page struct to pass through data that gets used for the pages
type Page struct {
	Path string
	Data any
}

func (s *Site) Handle(route string, page Page) {
	s.mux.HandleFunc(route, func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		s.Render(w, page.Path, page.Data)
	})
}
