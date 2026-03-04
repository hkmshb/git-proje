package server

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/hkmshb/git-proje/repo"
	"github.com/hkmshb/git-proje/templates"
)

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	// scan repositories
	repos, err := repo.Scan(s.config, s.logger)
	if err != nil {
		s.logger.Error("failed to scan repositories", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Failed to scan repositories"))
		return
	}

	cmp := templates.Index(&templates.IndexProps{Repositories: repos})
	templ.Handler(cmp).ServeHTTP(w, r)
}

func (s *Server) handleIssues(w http.ResponseWriter, r *http.Request) {
	cmp := templates.Issues()
	templ.Handler(cmp).ServeHTTP(w, r)
}
