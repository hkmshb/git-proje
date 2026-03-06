package gitbug

import (
	"fmt"
	"strings"

	"github.com/git-bug/git-bug/cache"
)

var (
	ValidColumns = map[string]bool{
		"backlog": true,
		"todo":    true,
		"doing":   true,
		"blocked": true,
		"done":    true,
	}
)

func SetIssueColumn(bc *cache.BugCache, column string) error {
	if !ValidColumns[column] {
		return fmt.Errorf("invalid column name: %s", column)
	}

	snapshot := bc.Snapshot()
	label := "status:" + column

	// collect existing status:* labels to remove
	var toRemove []string
	for _, label := range snapshot.Labels {
		labelstr := string(label)
		if strings.HasPrefix(labelstr, "status:") {
			toRemove = append(toRemove, labelstr)
		}
	}

	// add new status label, remove old ones
	_, _, err := bc.ChangeLabels([]string{label}, toRemove)
	if err != nil {
		return fmt.Errorf("failed to change status label: %w", err)
	}

	// commit the changes to git
	if err := bc.Commit(); err != nil {
		return fmt.Errorf("failed to commit status label: %w", err)
	}

	return nil
}

func UpdateColumnLabel(bc *cache.BugCache, column string) error {
	return SetIssueColumn(bc, column)
}
