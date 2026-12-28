// Package migrations is the database schema, as numbered goose files applied in order.
// Add a change as a new file (002_..., 003_...); never edit one that has already run anywhere.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
