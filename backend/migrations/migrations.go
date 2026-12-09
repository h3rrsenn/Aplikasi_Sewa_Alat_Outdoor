// Package migrations embeds the goose SQL migrations so they run automatically on deploy.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
