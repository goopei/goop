//go:build wireinject

package wire

import (
	"github.com/google/wire"
	"github.com/qualanwoodard/goop/database/internal/cli"
)

// Initialize constructs the application's dependencies; cleanup closes the database.
func Initialize() (Dependencies, func(), error) {
	wire.Build(
		newSecrets,
		newDB,
		newMigrator,
		cli.New,
		wire.Struct(new(Dependencies), "*"),
	)
	return Dependencies{}, nil, nil
}
