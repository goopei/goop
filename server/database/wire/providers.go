// Package wire builds the migrate command's dependencies. Regenerate wire_gen.go with
// `go tool wire ./wire`.
package wire

import (
	"database/sql"
	"errors"

	_ "github.com/jackc/pgx/v5/stdlib" // the "pgx" database/sql driver
	"github.com/pressly/goose/v3"
	"github.com/spf13/cobra"

	"github.com/qualanwoodard/goop/database/migrations"
	"github.com/qualanwoodard/goop/secrets"
)

// Dependencies holds the initialized dependencies used by the application.
type Dependencies struct {
	CLI *cobra.Command
}

func newSecrets() (secrets.Store, error) {
	// shortcut: always the local secrets file, relative to database/; choose the secret-manager Store here when production has one.
	return secrets.Open("../../secrets/files/local.json", secrets.Database)
}

// newDB opens the database; sql.Open does not connect, so commands that never query it work without one.
func newDB(store secrets.Store) (*sql.DB, func(), error) {
	url, err := store.Get(secrets.PostgresURL)
	if err != nil {
		return nil, nil, err
	}
	if url == "" {
		return nil, nil, errors.New("secret POSTGRES_URL must be set")
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, nil, err
	}
	return db, func() { db.Close() }, nil
}

// newMigrator is goose over the schema in migrations/.
func newMigrator(db *sql.DB) (*goose.Provider, error) {
	return goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
}
