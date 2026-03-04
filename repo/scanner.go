package repo

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/hkmshb/git-proje/config"
)

func Scan(config *config.Config, log *slog.Logger) ([]*Repository, error) {
	log.Info("starting repository scan", "config", config)

	entries, err := os.ReadDir(config.BaseDir)
	if err != nil {
		log.Error("failed to read base directory", "config", config, "error", err)
		return nil, err
	}

	var repos []*Repository
	for _, entry := range entries {
		// skip if not a directory
		if !entry.IsDir() {
			log.Debug("skipping non-directory entry", "name", entry.Name())
			continue
		}

		// skip hidden dirs
		if strings.HasPrefix(entry.Name(), ".") {
			log.Debug("skipping hidden directory", "name", entry.Name())
			continue
		}

		dirpath := filepath.Join(config.BaseDir, entry.Name())
		gitpath := filepath.Join(dirpath, ".git")

		gitInfo, err := os.Stat(gitpath)
		if err != nil || !gitInfo.IsDir() {
			log.Debug("skipping non-git directory", "name", entry.Name())
			continue
		}

		log.Debug("found git repository", "name", entry.Name(), "path", dirpath)
		repos = append(repos, &Repository{
			Name: entry.Name(),
			Path: dirpath,
		})
	}

	log.Info("repository scan complete", "count", len(repos))
	return repos, nil
}
