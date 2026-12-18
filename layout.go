package mini

import (
	"html/template"
	"net/http"
)

// Parse layout files from templates
func (s *Site) Layout(layout string) {
	s.templates = template.Must(
		template.ParseFiles(layout),
	)
}

// Function to handle site rendering using layout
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
