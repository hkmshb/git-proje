package server

import (
	"fmt"
	"net/http"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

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

	showAll, _ := strconv.ParseBool(r.URL.Query().Get("show-all"))
	if !showAll {
		parts := make([]*repo.Repository, 0, 4)
		for _, rp := range repos {
			if rp.IsGitBug() {
				parts = append(parts, rp)
			}
		}

		repos = parts
	}

	cmp := templates.Index(&templates.IndexProps{Repositories: repos, ShowAll: showAll})
	templ.Handler(cmp).ServeHTTP(w, r)
}

func (s *Server) handleIssues(w http.ResponseWriter, r *http.Request) {
	props, err := s.getIssues(r)
	if err != nil {
		s.Error(w, err, "failed to get issues")
		return
	}

	cmp := templates.Issues(props)
	templ.Handler(cmp).ServeHTTP(w, r)
}

func (s *Server) handleBoard(w http.ResponseWriter, r *http.Request) {
	props, err := s.getIssues(r)
	if err != nil {
		s.Error(w, err, "failed to get issues")
		return
	}

	// sort issues by status:* label
	cards := map[string][]gitbug.Issue{
		"status:backlog": make([]gitbug.Issue, 0, 8),
		"status:todo":    make([]gitbug.Issue, 0, 2),
		"status:doing":   make([]gitbug.Issue, 0, 2),
		"status:done":    make([]gitbug.Issue, 0, 8),
	}

	for _, issue := range props.Issues {
		idx := slices.IndexFunc(issue.Labels, func(label string) bool {
			return strings.HasPrefix(label, "status:")
		})

		slot := "status:backlog"
		if issue.Status == "closed" {
			slot = "status:done"
		} else {
			if idx != -1 {
				slot = issue.Labels[idx]
			}
		}

		cards[slot] = append(cards[slot], issue)
	}

	cmp := templates.Board(&templates.BoardProps{
		Repository: props.Repository,
		Issues:     props.Issues,
		Columns:    []string{"backlog", "todo", "doing", "done"},
		Cards:      cards,
	})

	templ.Handler(cmp).ServeHTTP(w, r)
}

func (s *Server) getIssues(r *http.Request) (*templates.IssuesProps, error) {
	vars := mux.Vars(r)
	rp, err := repo.Load(filepath.Join(s.config.BaseDir, vars["repo"]))
	if err != nil {
		return nil, fmt.Errorf("failed to load repository: %w", err)
	}

	client, err := gitbug.NewClient(rp.Path, s.logger)
	if err != nil {
		return nil, fmt.Errorf("failed to build repo cache: %w", err)
	}
	defer client.Close()

	issues, err := client.Issues(r.Context())
	if err != nil {
		return nil, fmt.Errorf("failed to list repo issues: %w", err)
	}

	sort.Slice(issues, func(i, j int) bool {
		return issues[i].CreatedAt.After(issues[j].CreatedAt)
	})

	return &templates.IssuesProps{
		Repository: rp,
		Issues:     issues,
	}, nil
}

func (s *Server) Error(w http.ResponseWriter, err error, msg string) {
	s.logger.Error(msg, "error", err)
	w.WriteHeader(http.StatusInternalServerError)
	w.Write([]byte(msg))
}
