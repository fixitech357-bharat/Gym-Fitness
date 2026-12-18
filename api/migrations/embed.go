package migrations

import "embed"

// FS holds all SQL migrations in filename order.
//
//go:embed *.sql
var FS embed.FS
