// Package migrations contains every change of the database, in order.
package migrations

import "embed"

// Files contains the SQL files.
//
//go:embed *.sql
var Files embed.FS
