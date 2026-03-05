package server

import (
	"net/http"
	"path/filepath"
	"sort"

	"github.com/a-h/templ"
	"github.com/gorilla/mux"
	"github.com/hkmshb/git-proje/gitbug"
	"github.com/hkmshb/git-proje/repo"
	"github.com/hkmshb/git-proje/templates"
)

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	repos, err := repo.Scan(s.config, s.logger)
	if err != nil {
		s.Error(w, err, "failed repositories scan")
		return
	}

	cmp := templates.Index(&templates.IndexProps{Repositories: repos})
	templ.Handler(cmp).ServeHTTP(w, r)
}

func (s *Server) handleIssues(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	repo, err := repo.Load(filepath.Join(s.config.BaseDir, vars["repo"]))
	if err != nil {
		s.Error(w, err, "failed to load repository")
		return
	}

	client, err := gitbug.NewClient(repo.Path, s.logger)
	if err != nil {
		s.Error(w, err, "failed to build repo cache")
		return
	}
	defer client.Close()

	issues, err := client.Issues(r.Context())
	if err != nil {
		s.Error(w, err, "failed to list repo issues")
		return
	}

	sort.Slice(issues, func(i, j int) bool {
		return issues[i].CreatedAt.After(issues[j].CreatedAt)
	})

	cmp := templates.Issues(&templates.IssuesProps{
		Repository: repo,
		Issues:     issues,
	})

	templ.Handler(cmp).ServeHTTP(w, r)
}

func (s *Server) handleBoard(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	repo, err := repo.Load(filepath.Join(s.config.BaseDir, vars["repo"]))
	if err != nil {
		s.Error(w, err, "failed to load repository")
		return
	}

	client, err := gitbug.NewClient(repo.Path, s.logger)
	if err != nil {
		s.Error(w, err, "failed to build repo cache")
		return
	}
	defer client.Close()

	issues, err := client.Issues(r.Context())
	if err != nil {
		s.Error(w, err, "failed to list repo issues")
		return
	}

	sort.Slice(issues, func(i, j int) bool {
		return issues[i].CreatedAt.After(issues[j].CreatedAt)
	})

	cmp := templates.Board(&templates.IssuesProps{
		Repository: repo,
		Issues:     issues,
	})

	templ.Handler(cmp).ServeHTTP(w, r)
}

func (s *Server) Error(w http.ResponseWriter, err error, msg string) {
	s.logger.Error(msg, "error", err)
	w.WriteHeader(http.StatusInternalServerError)
	w.Write([]byte(msg))
}
