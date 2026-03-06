package gitbug

import (
	"time"
)

type Issue struct {
	ID        string
	Title     string
	Status    string
	Labels    []string
	CreatedAt time.Time
}

func (i Issue) ShortID() string {
	return i.ID[:7]
}
