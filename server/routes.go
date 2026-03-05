package server

import "github.com/gorilla/mux"

func (s *Server) registerRoutes(r *mux.Router) {
	r.HandleFunc("/", s.handleIndex).Methods("GET")
	r.HandleFunc("/{repo}", s.handleIssues).Methods("GET")
	r.HandleFunc("/{repo}/board", s.handleBoard).Methods("GET")
}
