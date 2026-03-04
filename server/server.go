package server

import (
	"log/slog"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/hkmshb/git-proje/assets"
	"github.com/hkmshb/git-proje/config"
)

type Server struct {
	config *config.Config
	logger *slog.Logger
	router *mux.Router
}

func New(config *config.Config, logger *slog.Logger) *Server {
	s := &Server{
		config: config,
		logger: logger,
		router: mux.NewRouter(),
	}

	s.router.Use(RequestLogMiddleware(logger))
	s.router.PathPrefix("/assets/").
		Handler(http.StripPrefix("/assets/", http.FileServerFS(assets.FS)))

	{
		r := s.router.PathPrefix("/").Subrouter()
		s.registerRoutes(r)
	}

	return s
}

func (s *Server) Router() *mux.Router {
	return s.router
}

func (s *Server) Start(addr string) error {
	s.logger.Info("starting http server", "address", addr)
	return http.ListenAndServe(addr, s.router)
}
