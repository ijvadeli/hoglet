package hoglet

import (
	"html/template"
	"net/http"
)

// Layout sets the global layout template for your Site.
//
// Usage: Site.Layout("path/file")
func (s *Site) Layout(layout string) {
	s.templates = template.Must(
		template.ParseFiles(layout),
	)
}

// Render renders the Site using page and data
func (s *Site) Render(
	w http.ResponseWriter,
	page string,
	data any,
) {
	// Error handling
	tmpl, err := s.templates.Clone()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	_, err = tmpl.ParseFiles(page)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	err = tmpl.ExecuteTemplate(w, "base", data)
	if err != nil {
		http.Error(w, err.Error(), 500)
	}
}
