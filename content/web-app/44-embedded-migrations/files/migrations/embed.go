// Package migrations contains every change of the database, in order.
package migrations

import "embed"

//go:embed *.sql
var Files embed.FS
