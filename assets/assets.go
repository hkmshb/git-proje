package assets

import "embed"

//go:embed css/* img/* js/* vendor/*
var FS embed.FS
