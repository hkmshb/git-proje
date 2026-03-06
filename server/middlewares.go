package server

import (
	"context"
	"log/slog"
	"net/http"
	"path/filepath"

	"github.com/gorilla/mux"
	"github.com/hkmshb/git-proje/config"
	"github.com/hkmshb/git-proje/repo"
)

func RequestMiddleware(logger *slog.Logger) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			logger.Info(
				"http request ",
				"method", r.Method,
				"path", r.URL.Path,
			)

			ctx := context.WithValue(r.Context(), config.ReqContextKey, r.URL.Path)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RepositoryMiddleware(cfg *config.Config) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			vars := mux.Vars(r)
			rp, err := repo.Load(filepath.Join(cfg.BaseDir, vars["repo"]))
			if err == nil {
				ctx := context.WithValue(r.Context(), config.RepoContextKey, rp)
				r = r.WithContext(ctx)
			}

			next.ServeHTTP(w, r)
		})
	}
}
