package server

import (
	"fmt"
	"net/http"

	"github.com/a-h/templ"
	"github.com/gorilla/mux"
	"github.com/hkmshb/git-proje/repo"
	"github.com/hkmshb/git-proje/templates"
)

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	repos, err := repo.Scan(s.config, s.logger)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("falied repositories scan"))
		return
	}

	cmp := templates.Index(&templates.IndexProps{Repositories: repos})
	templ.Handler(cmp).ServeHTTP(w, r)
}

func (s *Server) handleIssues(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "repo: %s", vars["repo"])
}
