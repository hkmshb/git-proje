package repo

import (
	"os"
	"path/filepath"
)

// Repository represents a local Git repository
type Repository struct {
	Name string
	Path string

	desc *string
}

func (r Repository) Description() string {
	if r.desc != nil {
		return *r.desc
	}

	descFilePath := filepath.Join(r.Path, ".git", "description")
	info, err := os.Stat(descFilePath)
	if os.IsNotExist(err) || info.IsDir() {
		r.desc = Ptr("")
		return *r.desc
	}

	buf, err := os.ReadFile(descFilePath)
	if err != nil {
		r.desc = Ptr("")
		return *r.desc
	}

	r.desc = Ptr(string(buf))
	return *r.desc
}

func (r Repository) IsBare() bool {
	return false
}

func Ptr[T any](v T) *T {
	return &v
}
