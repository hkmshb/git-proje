package server

import (
	"encoding/json"
	"net/http"
	"path/filepath"

	"github.com/gorilla/mux"
	"github.com/hkmshb/git-proje/gitbug"
	"github.com/hkmshb/git-proje/repo"
)

func (s *Server) handleMoveCard(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Column string
	}

	vars := mux.Vars(r)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.Error(w, err, "failed to parse move request")
		return
	}

	rp, err := repo.Load(filepath.Join(s.config.BaseDir, vars["repo"]))
	if err != nil {
		s.Error(w, err, "failed to load repo")
		return
	}

	client, err := gitbug.NewClient(rp.Path, s.logger)
	if err != nil {
		s.Error(w, err, "failed to open client")
		return
	}
	defer client.Close()

	bc, err := client.GetBugCache(vars["id"])
	if err != nil {
		s.Error(w, err, "failed to get bug cache")
		return
	}

	if err := gitbug.SetIssueColumn(bc, req.Column); err != nil {
		s.Error(w, err, "failed to update column")
		return
	}

	w.Header().Add("hx-trigger", "refresh-board")
	w.Write([]byte("issued moved successfully"))
}
