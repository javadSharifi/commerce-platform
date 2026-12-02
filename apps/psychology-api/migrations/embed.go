package migrations

import "embed"

// Files embeds all SQL up/down migration files in this package.
//
//go:embed *.sql
var Files embed.FS
