package server

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/hkmshb/git-proje/templates"
)

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	cmp := templates.Index()
	templ.Handler(cmp).ServeHTTP(w, r)
}
