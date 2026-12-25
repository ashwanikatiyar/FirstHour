// Package migrations holds the database schema as numbered SQL files. A file is
// never changed after it has been released; a new one is added instead.
package migrations

import "embed"

// Files are applied in name order.
//
//go:embed *.sql
var Files embed.FS
