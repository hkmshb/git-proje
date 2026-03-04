package assets

import "embed"

//go:embed css/* img/* vendor/*
var FS embed.FS
