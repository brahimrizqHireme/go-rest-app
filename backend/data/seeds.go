package data

import "embed"

//go:embed seeds/*.json
var SeedFiles embed.FS
