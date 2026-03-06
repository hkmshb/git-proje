package server

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/hkmshb/git-proje/assets"
	"github.com/hkmshb/git-proje/config"
)

func (s *Server) registerRoutes(r *mux.Router, config *config.Config) {
	r.PathPrefix("/assets/").
		Handler(http.StripPrefix("/assets/", http.FileServerFS(assets.FS)))

	r.HandleFunc("/", s.handleIndex).Methods("GET")

	{
		rs := r.PathPrefix("/{repo}").Subrouter()
		rs.Use(RepositoryMiddleware(config))

		rs.HandleFunc("", s.handleIssues).Methods("GET")
		rs.HandleFunc("/board", s.handleBoard).Methods("GET")
	}

	{
		sr := r.PathPrefix("/api/repo/{repo}").Subrouter()
		sr.HandleFunc("/issue/{id}/move", s.handleMoveCard).Methods("POST")
	}
}
