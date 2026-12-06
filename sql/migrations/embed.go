package migrations

import "embed"

// FS embeds all SQL migration files in this directory for goose.
//
//go:embed *.sql
var FS embed.FS
