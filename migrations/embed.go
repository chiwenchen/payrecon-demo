// Package migrations embeds the SQL migrations into the binary.
package migrations

import "embed"

// FS holds the paired *.up.sql and *.down.sql files.
//
//go:embed *.sql
var FS embed.FS
