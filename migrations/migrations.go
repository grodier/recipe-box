// Package migrations embeds the goose SQL migrations.
package migrations

import "embed"

// FS holds the migrations, applied in order by www migrate.
//
//go:embed *.sql
var FS embed.FS
