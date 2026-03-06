package gitbug

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/git-bug/git-bug/cache"
	"github.com/git-bug/git-bug/entities/common"
	"github.com/git-bug/git-bug/repository"
)

type Client struct {
	cache *cache.RepoCache
	path  string
}

func NewClient(repoPath string, log *slog.Logger) (*Client, error) {
	repo, err := repository.OpenGoGitRepo(repoPath, "git-bug", nil)
	if err != nil {
		return nil, fmt.Errorf("Failed to open repository: %w", err)
	}

	repoCache, cacheChan := cache.NewRepoCache(repo)
	loadEvents(cacheChan, log)

	return &Client{
		cache: repoCache,
		path:  repoPath,
	}, nil
}

func (c *Client) Close() error {
	if c.cache != nil {
		c.cache.Close()
	}
	return nil
}

func (c *Client) GetBugCache(issueID string) (*cache.BugCache, error) {
	bc, err := c.cache.Bugs().ResolvePrefix(issueID)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve bug: %w", err)
	}

	return bc, nil
}

func (c *Client) Issues(ctx context.Context) ([]Issue, error) {
	bugs := c.cache.Bugs().AllIds()
	var issues []Issue

	for _, id := range bugs {
		bug, err := c.cache.Bugs().Resolve(id)
		if err != nil {
			continue
		}

		snapshot := bug.Snapshot()

		status := "open"
		if snapshot.Status == common.ClosedStatus {
			status = "closed"
		}

		labels := []string{}
		for _, label := range snapshot.Labels {
			norm := string(label)
			labels = append(labels, norm)
		}

		issues = append(issues, Issue{
			ID:        snapshot.Id().String(),
			Title:     snapshot.Title,
			Status:    status,
			Labels:    labels,
			CreatedAt: snapshot.CreateTime,
		})
	}

	return issues, nil
}

func loadEvents(events chan cache.BuildEvent, log *slog.Logger) {
	var cacheErrors []error
	var eventCount int

	for e := range events {
		eventCount++
		log.Debug(
			"cache build event",
			"typename", e.Typename,
			"event_type", e.Event,
			"total", e.Total,
			"progress", e.Progress,
			"error", e.Err,
		)

		if e.Err != nil {
			cacheErrors = append(cacheErrors, e.Err)
		}
	}
}
