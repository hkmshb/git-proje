package assets

import "embed"

//go:embed css/* js/* vendor/*
var FS embed.FS
