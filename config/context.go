package config

type ContextKey int

const (
	RepoContextKey ContextKey = iota + 1
	ReqContextKey
)
